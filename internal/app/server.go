package app

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/grpcapi"
	"github.com/weizn11/atlas-local-docs/internal/httpapi"
	"github.com/weizn11/atlas-local-docs/internal/jobs"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/seed"
	"github.com/weizn11/atlas-local-docs/internal/store"
	"google.golang.org/grpc"
)

type Server struct {
	mu         sync.Mutex
	cfg        config.Config
	db         *sql.DB
	httpServer *http.Server
	grpcServer *grpc.Server
	grpcClient *grpcapi.Client
}

func NewServer(cfg config.Config) (*Server, error) {
	return &Server{cfg: cfg}, nil
}

func (s *Server) Run(ctx context.Context) error {
	if !s.mu.TryLock() {
		return errors.New("server already in use")
	}
	defer s.mu.Unlock()
	lock, err := runtime.LockDataRoot(s.cfg.DataRoot)
	if err != nil {
		return err
	}
	defer lock.Close()
	// 先关闭数据库，再释放目录锁，避免另一个进程在旧连接存活时重置。
	defer func() {
		if s.db != nil {
			s.db.Close()
			s.db = nil
		}
	}()
	if s.db == nil {
		if _, err := os.Stat(s.cfg.DBPath); errors.Is(err, os.ErrNotExist) {
			if err := s.reset(); err != nil {
				return err
			}
		} else {
			db, err := store.Open(s.cfg.DBPath)
			if err != nil {
				return err
			}
			s.db = db
		}
	}
	if err := runtime.EnsureRuntimePaths(s.cfg); err != nil {
		return err
	}

	processor := jobs.NewProcessor(s.cfg, s.db)
	workerCtx, stopWorker := context.WithCancel(ctx)
	defer stopWorker()
	go processor.Run(workerCtx)

	grpcListener, err := runtime.ListenTCP(s.cfg.BindHost, s.cfg.GRPCPort)
	if err != nil {
		return err
	}
	defer grpcListener.Close()

	s.grpcServer = grpcapi.NewGRPCServer(s.cfg, s.db, processor)
	go s.grpcServer.Serve(grpcListener)

	s.grpcClient, err = grpcapi.NewClient(s.cfg)
	if err != nil {
		return err
	}

	httpListener, err := runtime.ListenTCP(s.cfg.BindHost, s.cfg.HTTPPort)
	if err != nil {
		return err
	}
	defer httpListener.Close()

	s.httpServer = &http.Server{
		Handler:           httpapi.NewRouter(s.cfg, s.db, s.grpcClient),
		ReadHeaderTimeout: 5 * time.Second,
	}

	httpErrCh := make(chan error, 1)
	go func() {
		if err := s.httpServer.Serve(httpListener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			httpErrCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = s.httpServer.Shutdown(shutdownCtx)
		s.grpcServer.GracefulStop()
		return nil
	case err := <-httpErrCh:
		s.grpcServer.Stop()
		return err
	}
}

func (s *Server) Reset(ctx context.Context) error {
	_ = ctx
	if !s.mu.TryLock() {
		return errors.New("stop the server before reset")
	}
	defer s.mu.Unlock()
	lock, err := runtime.LockDataRoot(s.cfg.DataRoot)
	if err != nil {
		return err
	}
	defer lock.Close()
	defer func() {
		if s.db != nil {
			s.db.Close()
			s.db = nil
		}
	}()
	return s.reset()
}

func (s *Server) reset() error {
	if s.db != nil {
		_ = s.db.Close()
		s.db = nil
	}
	if err := runtime.ResetDataRoot(s.cfg); err != nil {
		return err
	}
	db, err := store.Open(s.cfg.DBPath)
	if err != nil {
		return err
	}
	if err := store.Migrate(db); err != nil {
		db.Close()
		return err
	}
	if err := seed.SeedBaseline(db, s.cfg); err != nil {
		db.Close()
		return err
	}
	if err := seed.SeedRuntimeFixtures(db, s.cfg); err != nil {
		db.Close()
		return err
	}
	s.db = db
	return nil
}

func (s *Server) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}
