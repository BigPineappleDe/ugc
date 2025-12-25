package server

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"ugc/api/internal/pkg/logger"

	"go.uber.org/zap"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/7/28 20:58
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: 服务器
 *
 */

type Server struct {
	Addr         string
	Handler      http.Handler
	ShutdownTime time.Duration
}

func New(addr string, handler http.Handler) *Server {
	return &Server{
		Addr:         addr,
		Handler:      handler,
		ShutdownTime: 5 * time.Second,
	}
}

func (s *Server) Run() error {
	srv := &http.Server{
		Addr:    s.Addr,
		Handler: s.Handler,
	}

	// 监听服务启动错误通道
	errChan := make(chan error, 1)
	go func() {
		logger.Log.Info("Server starting", zap.String("addr", s.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errChan <- err
		}
		close(errChan)
		//logger.Log.Fatal("ListenAndServe failed", zap.Error(err))
	}()

	// 创建监听退出信号的通道
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		logger.Log.Info("Shutdown signal received", zap.String("signal", sig.String()))

	case err := <-errChan:
		if err != nil {
			logger.Log.Error("Server failed to start", zap.Error(err))
			return err
		}
	}

	// 优雅关闭，设置超时上下文
	ctx, cancel := context.WithTimeout(context.Background(), s.ShutdownTime)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Error("Server forced to shutdown", zap.Error(err))
		return err
	}

	logger.Log.Info("Server exited gracefully")
	return nil
}
