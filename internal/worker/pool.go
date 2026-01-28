package worker

import (
	"context"
	"log/slog"
	"sync"

	"spotify-playlist-downloader/internal/database"
	"spotify-playlist-downloader/internal/downloader"
	"spotify-playlist-downloader/internal/models"
)

type Task struct {
	Playlist models.Playlist
	Track    models.Track
}

type Pool struct {
	db         *database.DB
	downloader *downloader.Downloader
	tasks      chan Task
	wg         sync.WaitGroup
}

func NewPool(db *database.DB, dl *downloader.Downloader, workerCount int) *Pool {
	p := &Pool{
		db:         db,
		downloader: dl,
		tasks:      make(chan Task, 100),
	}

	p.wg.Add(workerCount)
	for i := 0; i < workerCount; i++ {
		go p.worker(i)
	}

	return p
}

func (p *Pool) Enqueue(task Task) {
	p.tasks <- task
}

func (p *Pool) worker(id int) {
	defer p.wg.Done()
	slog.Debug("Worker started", "worker_id", id)

	for task := range p.tasks {
		ctx := context.Background()

		filePath, err := p.downloader.Download(ctx, task.Playlist, task.Track)
		if err != nil {
			slog.Error("Download failed", "track", task.Track.Title, "error", err)
			continue
		}

		// Update database: mark as downloaded for this playlist
		task.Track.FilePath = filePath
		err = p.db.SaveTrack(task.Track)
		if err != nil {
			slog.Error("Failed to save track to DB", "track", task.Track.Title, "error", err)
		}
	}
}

func (p *Pool) Shutdown() {
	close(p.tasks)
	p.wg.Wait()
}
