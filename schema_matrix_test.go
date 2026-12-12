package main

import (
	"testing"

	"github.com/duxweb/aula/aulatest"
)

func TestProjectSchema(t *testing.T) {
	aulatest.CheckSchema(t, projectModules)
}
