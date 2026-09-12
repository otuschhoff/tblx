package guimodel

import "github.com/otuschhoff/tabular"

type Payload = tabular.GUITablePayload
type Column = tabular.GUIColumn
type Stats = tabular.GUITableStats

func PayloadFor(model tabular.Table) Payload { return model.GUIPayload() }
func Table(payload Payload) tabular.Table    { return tabular.FromSpec(payload.Spec()) }
