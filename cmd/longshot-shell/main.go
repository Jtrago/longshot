// Command longshot-shell is the public preview edition of Longshot: the
// banner and table rendering with built-in sample data. It makes no network
// requests.
package main

import "os"

func main() {
	os.Exit(Run(os.Args[1:], DefaultEnv()))
}
