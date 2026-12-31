package main

import "let-use-bash/internal/manage"

func main() { manage.Main("admin", "admin [status] [--json] | admin check", run) }
