package main

import "let-use-bash/internal/manage"

func main() { manage.Main("startup", "startup [list | search TEXT] [--json] | startup open", run) }
