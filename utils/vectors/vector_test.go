package vectors

import (
	"testing"
	"unsafe"
)

func TestVectorSlice(t *testing.T) {
	data := []int32{1, 2, 3}
	vector := NewVectorFromC(int32(len(data)), int32(cap(data)), &data[0])

	result := vector.Slice()
	if len(result) != len(data) {
		t.Fatalf("Slice() length = %d, want %d", len(result), len(data))
	}
	for i := range data {
		if result[i] != data[i] {
			t.Errorf("Slice()[%d] = %d, want %d", i, result[i], data[i])
		}
	}

	result[1] = 42
	if data[1] != result[1] {
		t.Errorf("Slice() does not share the Vector's backing data")
	}
}

func TestVectorSliceWithConverter(t *testing.T) {
	type cValue struct {
		value   int32
		padding int32
	}
	type goValue struct {
		cData *cValue
	}

	data := []cValue{
		{value: 11, padding: 101},
		{value: 22, padding: 202},
		{value: 33, padding: 303},
	}
	vector := NewVectorFromCWithConverter(
		int32(len(data)),
		int32(cap(data)),
		unsafe.Pointer(&data[0]),
		unsafe.Sizeof(data[0]),
		func(data unsafe.Pointer) *goValue {
			return &goValue{cData: (*cValue)(data)}
		},
	)

	result := vector.Slice()
	if len(result) != len(data) {
		t.Fatalf("Slice() length = %d, want %d", len(result), len(data))
	}
	for i := range data {
		if result[i].cData != &data[i] {
			t.Errorf("Slice()[%d] wraps %p, want %p", i, result[i].cData, &data[i])
		}
		if result[i].cData.value != data[i].value {
			t.Errorf("Slice()[%d].value = %d, want %d", i, result[i].cData.value, data[i].value)
		}
	}
}

func TestVectorSliceWithPointerElements(t *testing.T) {
	type cValue struct {
		value int32
	}
	type goValue struct {
		cData *cValue
	}

	values := []cValue{{value: 11}, {value: 22}, {value: 33}}
	data := []*cValue{&values[0], &values[1], &values[2]}
	vector := NewVectorFromCWithConverter(
		int32(len(data)),
		int32(cap(data)),
		unsafe.Pointer(&data[0]),
		unsafe.Sizeof(data[0]),
		func(data unsafe.Pointer) *goValue {
			return &goValue{cData: *(**cValue)(data)}
		},
	)

	result := vector.Slice()
	for i := range data {
		if result[i].cData != data[i] {
			t.Errorf("Slice()[%d] wraps %p, want %p", i, result[i].cData, data[i])
		}
	}
}

func TestVectorSliceWithUnknownElementSize(t *testing.T) {
	type value struct{}

	vector := NewVectorFromCWithConverter(
		int32(2),
		int32(2),
		unsafe.Pointer(new(byte)),
		0,
		func(data unsafe.Pointer) *value { return &value{} },
	)

	defer func() {
		if recover() == nil {
			t.Fatal("Slice() did not panic for an unknown C element size")
		}
	}()
	vector.Slice()
}

func TestVectorSliceWithConverterAndEmptyData(t *testing.T) {
	type value struct{}

	vector := NewVectorFromCWithConverter(
		int32(0),
		int32(0),
		nil,
		0,
		func(data unsafe.Pointer) *value {
			t.Fatal("converter called for nil data")
			return nil
		},
	)

	if vector.Data == nil {
		t.Fatal("Data is nil for an empty converted Vector")
	}
	if result := vector.Slice(); len(result) != 0 {
		t.Fatalf("Slice() length = %d, want 0", len(result))
	}
}
