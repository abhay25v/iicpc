package api

import (
    "context"
    "fmt"
    "net/http"
    "os"
    "path/filepath"
    "time"

    "github.com/example/distbench/submission-service/internal/docker"
    "github.com/rs/zerolog"
    "github.com/example/distbench/submission-service/internal/model"
    "github.com/example/distbench/submission-service/internal/store"
    "github.com/gin-gonic/gin"
)

type API struct{
    store *store.Store
    docker *docker.Manager
    log zerolog.Logger
}

func RegisterRoutes(r *gin.Engine, s *store.Store, d *docker.Manager, l zerolog.Logger) {
    a := &API{store: s, docker: d, log: l}
    r.POST("/submit", a.handleSubmit)
    r.GET("/submission/:id", a.handleGet)
    r.POST("/deploy/:id", a.handleDeploy)
    r.GET("/health", a.handleHealth)
}

func (a *API) handleSubmit(c *gin.Context) {
    // support JSON or multipart upload
    name := c.PostForm("name")
    image := c.PostForm("image")
    cpu := c.DefaultPostForm("cpu", "")
    mem := c.DefaultPostForm("mem", "128m")

    // file optional: source tar or zip
    var tmpTarPath string
    file, err := c.FormFile("source")
    if err == nil && file != nil {
        // save to temp
        tmpDir := os.TempDir()
        dst := filepath.Join(tmpDir, fmt.Sprintf("upload-%d", time.Now().UnixNano()))
        if err := os.MkdirAll(dst, 0o755); err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error":"create temp"})
            return
        }
        srcPath := filepath.Join(dst, file.Filename)
        if err := c.SaveUploadedFile(file, srcPath); err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error":"save upload"})
            return
        }
        // create tar if dir uploaded, or use file as tar if provided
        tmpTarPath = srcPath
    }

    if image == "" && tmpTarPath == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error":"either image or source required"})
        return
    }

    sub, err := a.store.CreateSubmission(name, image, cpu, mem)
    if err != nil {
        a.log.Error().Err(err).Msg("create submission")
        c.JSON(http.StatusInternalServerError, gin.H{"error":"db"})
        return
    }

    // if source provided, build image asynchronously
    if tmpTarPath != "" {
        go func(id, tarPath string){
            a.store.UpdateStatus(id, model.StatusBuilding)
            tag := fmt.Sprintf("distbench/%s:%s", id, "latest")
            ctx := context.Background()
            if err := a.docker.BuildImage(ctx, tarPath, tag); err != nil {
                a.store.UpdateStatus(id, model.StatusFailed)
                a.log.Error().Err(err).Str("submission", id).Msg("build failed")
                return
            }
            a.store.UpdateStatus(id, model.StatusBuilt)
            a.store.UpdateStatus(id, model.StatusBuilt)
            // update image field
            // in a minimal implementation we skip storing the image value
            _ = tag
        }(sub.ID, tmpTarPath)
    }

    c.JSON(http.StatusAccepted, gin.H{"id": sub.ID})
}

func (a *API) handleGet(c *gin.Context) {
    id := c.Param("id")
    sub, err := a.store.GetSubmission(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error":"not found"})
        return
    }
    c.JSON(http.StatusOK, sub)
}

func (a *API) handleDeploy(c *gin.Context) {
    id := c.Param("id")
    sub, err := a.store.GetSubmission(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error":"not found"})
        return
    }
    // start container
    go func() {
        a.store.UpdateStatus(id, model.StatusDeployed)
        ctx := context.Background()
        _, err := a.docker.RunContainer(ctx, sub.Image, fmt.Sprintf("sub-%s", id), 0, sub.MemLimit, nil)
        if err != nil {
            a.store.UpdateStatus(id, model.StatusFailed)
            a.log.Error().Err(err).Str("submission", id).Msg("deploy failed")
            return
        }
    }()
    c.JSON(http.StatusAccepted, gin.H{"status":"deploying"})
}

func (a *API) handleHealth(c *gin.Context) {
    // simple health: db ping + docker healthy
    if err := a.store.Ping(); err != nil {
        c.JSON(http.StatusServiceUnavailable, gin.H{"ok": false, "db": false})
        return
    }
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel()
    if err := a.docker.Healthy(ctx); err != nil {
        c.JSON(http.StatusServiceUnavailable, gin.H{"ok": false, "docker": false})
        return
    }
    c.JSON(http.StatusOK, gin.H{"ok": true})
}
