package stacktrace

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPool_GetAndPut(t *testing.T) {
	p := NewPool(func() int {
		return 42
	})

	val := p.Get()
	assert.Equal(t, 42, val, "Expected initial value to be 42")

	p.Put(100)
	val = p.Get()
	// sync.Pool may discard an item between Put and Get.
	assert.Contains(t, []int{42, 100}, val)
}

func TestPool_WithCustomType(t *testing.T) {
	type customStruct struct {
		Field string
	}

	p := NewPool(func() *customStruct {
		return &customStruct{Field: "test"}
	})

	obj := p.Get()
	assert.Equal(t, "test", obj.Field, "Expected initial field value to be 'test'")

	obj.Field = "updated"
	p.Put(obj)
	got := p.Get()
	if got == obj {
		assert.Equal(t, "updated", got.Field)
	} else {
		assert.Equal(t, "test", got.Field)
	}
}
