//go:build !e2e

package main

import "tns65/internal/webapi"

import "flag"

// В релизной сборке хуков нет: флаги --fake-* не регистрируются, ядро с ними
// не запускается (T-09-01, TestNoE2eHooksInRelease).
func addE2EBirthFlags(fs *flag.FlagSet) e2eBirthHooks { return nil }

func isE2ECoreFlag(arg string) bool { return false }

func runE2ECore(args []string) int { return 2 }

// applyE2EWebDeps — в релизной сборке e2e-подмен нет.
func applyE2EWebDeps(*webapi.Deps) {}
