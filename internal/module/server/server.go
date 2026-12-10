package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

// Serve previews a saved project on the local machine until ctx is canceled.
func Serve(ctx context.Context, projectPath string, port int, ready func(string)) error {
	root, err := os.OpenRoot(projectPath)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()

	e := echo.New()
	e.Use(middleware.RequestLogger(), middleware.Recover())
	handler := echo.WrapHandler(http.FileServerFS(root.FS()))
	e.GET("/*", handler)
	e.HEAD("/*", handler)

	config := echo.StartConfig{
		Address:    fmt.Sprintf("127.0.0.1:%d", port),
		HideBanner: true,
		HidePort:   true,
		ListenerAddrFunc: func(addr net.Addr) {
			ready("http://" + addr.String())
		},
	}
	return config.Start(ctx, e)
}
