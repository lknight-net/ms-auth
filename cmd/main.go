package main

import (
	"fmt"
	"ms-auth/config"
	"ms-auth/internal/app"
)

func main() {

	cfg, err := config.LoadConfig("./config/config.yaml")
	if err != nil {
		panic(err)
	}

	//printBanner()
	cfg.PrintlnString()

	err = app.Run(cfg)
	if err != nil {
		panic(err)
	}

}

func printBanner() {
	fmt.Println(`
___      _                                    _               _     
  / __\   _| |__   ___ _ __ _ __  ___ _   _  ___| |__   ___  ___(_)___ 
 / / | | | | '_ \ / _ \ '__| '_ \/ __| | | |/ __| '_ \ / _ \/ __| / __|
/ /__| |_| | |_) |  __/ |  | |_) \__ \ |_| | (__| | | | (_) \__ \ \__ \
\____/\__, |_.__/ \___|_|  | .__/|___/\__, |\___|_| |_|\___/|___/_|___/
      |___/                |_|        |___/
`)
}
