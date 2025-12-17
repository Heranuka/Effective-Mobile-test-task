// @title           Effective Test API
// @version         1.0
// @description     API для управления подписками.
// @BasePath        /api/v1
package main

import (
	"effective-test/cmd"
	_ "effective-test/cmd/app/docs"
	"os"
)

func main() {
	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}
