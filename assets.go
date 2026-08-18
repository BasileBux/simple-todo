package main

import "embed"

// webFS holds the static web assets (HTML, CSS, JS, PWA files, icons),
// embedded into the binary so deployment is a single file.
//
//go:embed web/*
var webFS embed.FS
