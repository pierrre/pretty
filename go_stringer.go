package pretty

import (
	"fmt"
	"reflect"

	"github.com/pierrre/go-libs/reflectutil"
	"github.com/pierrre/pretty/internal/itfassert"
)

var goStringerImplementsCache = reflectutil.NewImplementsCacheFor[fmt.GoStringer]()

// GoStringerWriter is a [ValueWriter] that handles [fmt.GoStringer].
//
// If [fmt.GoStringer.GoString] panics, [GoStringerWriter.WriteValue] returns false.
//
// It should be created with [NewGoStringerWriter].
type GoStringerWriter struct{}

// NewGoStringerWriter creates a new [GoStringerWriter].
func NewGoStringerWriter() *GoStringerWriter {
	return &GoStringerWriter{}
}

// WriteValue implements [ValueWriter].
func (vw *GoStringerWriter) WriteValue(st *State, v reflect.Value) bool {
	typ := v.Type()
	if !goStringerImplementsCache.ImplementedBy(typ) {
		return false
	}
	gsr, ok := itfassert.Assert[fmt.GoStringer](v)
	if !ok {
		return false
	}
	s, ok := func() (_ string, ok bool) {
		defer func() {
			if !ok {
				_ = recover()
			}
		}()
		return gsr.GoString(), true
	}()
	if !ok {
		return false
	}
	writeArrowWrappedString(st, "GoString() ")
	st.Writer.AppendString(s)
	return true
}

// Supports implements [SupportChecker].
func (vw *GoStringerWriter) Supports(typ reflect.Type) ValueWriter {
	var res ValueWriter
	if goStringerImplementsCache.ImplementedBy(typ) {
		res = vw
	}
	return res
}
