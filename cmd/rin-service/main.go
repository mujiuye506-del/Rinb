package main

import "let-use-bash/internal/manage"

func main() {
	manage.Main("service", "service [list | search TEXT | status NAME] [--json] | service open", run)
}
