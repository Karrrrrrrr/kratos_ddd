//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"github.com/google/wire"
	"kratos_ddd/biz"
	"kratos_ddd/service"
)

func initApp() (*App, func()) {
	panic(wire.Build(
		NewApp,
		service.ProviderSet,
		biz.ProviderSet))
}
