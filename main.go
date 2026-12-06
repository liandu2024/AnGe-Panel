package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"sun-panel/assets"
	"sun-panel/global"
	"sun-panel/initialize"
	"sun-panel/router"
)

//go:embed dist conf/conf.example.ini lang/zh-cn.ini lang/en-us.ini assets/version
var embeddedRootFS embed.FS

func init() {
	assets.RegisterEmbeddedFS(embeddedRootFS)
	if sub, err := fs.Sub(embeddedRootFS, "dist"); err == nil {
		global.EmbeddedWebFS = sub
	}
}

func main() {
	if err := initialize.InitApp(); err != nil {
		fmt.Fprintf(os.Stderr, "AnGe-Panel initialization error: %v\n", err)
		os.Exit(1)
	}

	listenAddr, _, _, err := initialize.ResolveEffectiveListenAddr()
	if err != nil {
		fmt.Fprintf(os.Stderr, "AnGe-Panel listen configuration error: %v\n", err)
		os.Exit(1)
	}

	if err := router.InitRouters(listenAddr); err != nil {
		fmt.Fprintf(os.Stderr, "AnGe-Panel server error: %v\n", err)
		os.Exit(1)
	}
}
