package pretty_test

import (
	"encoding/binary"
	"time"

	. "github.com/pierrre/pretty"
	"github.com/pierrre/pretty/internal/prettytest"
)

func init() {
	prettytest.AddCasesPrefix("GoStringer", []*prettytest.Case{
		{
			Name:  "Time",
			Value: time.Time{},
			ConfigureWriter: func(vw *CommonWriter) {
				vw.Time = nil
			},
		},
		{
			Name:  "BinaryLittleEndian",
			Value: binary.LittleEndian,
		},
		{
			Name:  "Panic",
			Value: &testGoStringer{panic: true},
		},
		{
			Name:  "SupportDisabled",
			Value: binary.LittleEndian,
			ConfigureWriter: func(vw *CommonWriter) {
				vw.Support = nil
			},
		},
		{
			Name:  "Disabled",
			Value: binary.LittleEndian,
			ConfigureWriter: func(vw *CommonWriter) {
				vw.GoStringer = nil
			},
			IgnoreBenchmark: true,
		},
	})
}

type testGoStringer struct {
	s     string
	panic bool
}

func (gsr *testGoStringer) GoString() string {
	if gsr.panic {
		panic("panic")
	}
	return gsr.s
}
