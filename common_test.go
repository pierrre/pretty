package pretty_test

import (
	"reflect"
	"testing"

	"github.com/pierrre/assert"
	. "github.com/pierrre/pretty"
)

func TestCommonValueWriterSetShowLen(t *testing.T) {
	vw := NewCommonWriter()
	vw.SetShowLen(true)
	assert.True(t, vw.Kind.Chan.ShowLen)
	assert.True(t, vw.Kind.Map.ShowLen)
	assert.True(t, vw.Kind.Slice.ShowLen)
	assert.True(t, vw.Kind.String.ShowLen)
	assert.True(t, vw.BytesHexDump.ShowLen)
	assert.True(t, vw.BytesableHexDump.ValueWriter.ShowLen)
	assert.True(t, vw.Stringer.ValueWriter.ShowLen)
}

func TestCommonValueWriterSetShowIndexes(t *testing.T) {
	vw := NewCommonWriter()
	vw.SetShowIndexes(true)
	assert.True(t, vw.Kind.Array.ShowIndexes)
	assert.True(t, vw.Kind.Slice.ShowIndexes)
}

type testSupportsWriter struct{}

func (testSupportsWriter) WriteValue(st *State, v reflect.Value) bool {
	st.Writer.AppendString("test")
	return true
}

func (testSupportsWriter) Supports(typ reflect.Type) ValueWriter {
	if typ == reflect.TypeFor[*testStruct]() {
		return testSupportsWriter{}
	}
	return nil
}

func TestCommonValueWriterSupportsByType(t *testing.T) {
	vw := NewCommonWriter()
	w := testSupportsWriter{}
	vw.ByType[reflect.TypeFor[*testStruct]()] = w
	assert.Equal(t, vw.Supports(reflect.TypeFor[*testStruct]()), ValueWriter(w))
}

func TestCommonValueWriterSupportsValueWriters(t *testing.T) {
	vw := NewCommonWriter()
	w := testSupportsWriter{}
	vw.ValueWriters = ValueWriters{w}
	assert.Equal(t, vw.Supports(reflect.TypeFor[*testStruct]()), ValueWriter(w))
}
