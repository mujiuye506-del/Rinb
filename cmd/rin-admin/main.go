package main

import "rinb/internal/manage"

func main() { manage.Main("admin", "admin [status] [--json] | admin check", run) }
