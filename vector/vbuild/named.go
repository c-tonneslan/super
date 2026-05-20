package vbuild

import (
	"github.com/brimdata/super"
	"github.com/brimdata/super/vector"
)

type namedBuilder struct {
	typ  *super.TypeNamed
	vals Builder
}

func (n *namedBuilder) Write(vec vector.Any) {
	n.vals.Write(vec.(*vector.Named).Any)
}

func (n *namedBuilder) Build() vector.Any {
	return vector.NewNamed(n.typ, n.vals.Build())
}
