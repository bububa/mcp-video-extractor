package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/bububa/mcp-video-extractor/internal/tools"
)

func main() {
	// Create MCP server
	s := server.NewMCPServer(
		"mcp-document-converter",
		"1.0.0",
		server.WithLogging(),
		server.WithToolCapabilities(true),
	)

	// Register convert_contents tool
	convertTool := mcp.NewTool("extract",
		mcp.WithDescription("Extract video infomation based on provided text or link"),
		mcp.WithString("content",
			mcp.Description("text message contains video page link"),
			mcp.Required(),
		),
	)

	// Add tool handler
	s.AddTool(convertTool, tools.ExtractHandler)

	var (
		host string
		port int
	)
	flag.StringVar(&host, "host", "", "sse server host")
	flag.IntVar(&port, "port", 0, "sse server port")
	flag.Parse()
	if host == "" || port == 0 {
		// Start server via stdio
		log.Println("mcp-video-extractor stdio started")
		if err := server.ServeStdio(s); err != nil {
			log.Println("mcp-video-extractor stdio exited")
			os.Exit(1)
		}
		return
	}
	startCtx := context.Background()
	srv := server.NewSSEServer(s)
	stopCtx, stop := signal.NotifyContext(startCtx, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		log.Println("mcp-video-extractor sse server started")
		if err := srv.Start(fmt.Sprintf("%s:%d", host, port)); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalln(err)
		}
	}()
	<-stopCtx.Done()
	stop()
	log.Println("mcp-video-extractor sse server exited")
	ctx, cancel := context.WithTimeout(startCtx, 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalln(err)
	}
}
