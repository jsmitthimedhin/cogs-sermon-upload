//go:build tools

// This file pins tool and test dependencies so they appear in go.mod.
package main

import (
	_ "gopkg.in/yaml.v3"
	_ "pgregory.net/rapid"
)
