package main

import (
	"strings"
	"testing"
)

func TestVectorReturnWrapper(t *testing.T) {
	tests := []struct {
		name          string
		vectorType    CIdentifier
		typedefs      map[CIdentifier]string
		structs       []StructDef
		wantStatement string
	}{
		{
			name:          "direct data",
			vectorType:    "ImVector_float",
			wantStatement: "vectors.NewVectorFromC(result.Size, result.Capacity, (*float32)(result.Data))",
		},
		{
			name:          "direct custom pointer",
			vectorType:    "ImVector_ImWchar",
			wantStatement: "vectors.NewVectorFromC(result.Size, result.Capacity, (*Wchar)(result.Data))",
		},
		{
			name:          "wrapped struct",
			vectorType:    "ImVector_ImDrawCmd",
			typedefs:      map[CIdentifier]string{"ImDrawCmd": "struct ImDrawCmd"},
			structs:       []StructDef{{Name: "ImDrawCmd"}},
			wantStatement: "vectors.NewVectorFromCWithConverter(result.Size, result.Capacity, unsafe.Pointer(result.Data), unsafe.Sizeof(*result.Data)",
		},
		{
			name:          "pointer elements",
			vectorType:    "ImVector_ImDrawListPtr*",
			typedefs:      map[CIdentifier]string{"ImDrawList": "struct ImDrawList"},
			structs:       []StructDef{{Name: "ImDrawList"}},
			wantStatement: "unsafe.Sizeof(uintptr(0)), func(data unsafe.Pointer) *DrawList { return NewDrawListFromC(*(*unsafe.Pointer)(data)) }",
		},
		{
			name:          "opaque elements",
			vectorType:    "ImVector_ImGuiDockRequest",
			typedefs:      map[CIdentifier]string{"ImGuiDockRequest": "struct ImGuiDockRequest"},
			wantStatement: "unsafe.Pointer(result.Data), 0, func(data unsafe.Pointer) *DockRequest",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context := newReturnWrapperTestContext(t)
			context.structs = test.structs
			for name, typedef := range test.typedefs {
				context.typedefs.data[name] = typedef
				context.typedefsNames[name] = true
			}

			wrapper, err := getReturnWrapper(test.vectorType, context)
			if err != nil {
				t.Fatalf("getReturnWrapper() error = %v", err)
			}
			if !strings.Contains(wrapper.returnStmt, test.wantStatement) {
				t.Errorf("return statement = %q, want it to contain %q", wrapper.returnStmt, test.wantStatement)
			}
		})
	}
}

func newReturnWrapperTestContext(t *testing.T) *Context {
	t.Helper()

	typedefSkipper, err := CreateSkipper([]CIdentifier(nil))
	if err != nil {
		t.Fatal(err)
	}
	structSkipper, err := CreateSkipper([]CIdentifier(nil))
	if err != nil {
		t.Fatal(err)
	}

	context := &Context{
		typedefs:       &Typedefs{data: make(map[CIdentifier]string)},
		typedefsNames:  make(map[CIdentifier]bool),
		enumNames:      make(map[CIdentifier]bool),
		refStructNames: make(map[CIdentifier]bool),
		refEnumNames:   make(map[CIdentifier]bool),
		refTypedefs:    make(map[CIdentifier]bool),
		preset: &Preset{
			TrimPrefix: []string{"ImGui", "Im"},
			SimpleTypes: map[CIdentifier][3]GoIdentifier{
				"ImWchar*": {"*Wchar", "(*C.ImWchar)", "imgui"},
			},
		},
		flags: &flags{PackageName: "imgui"},
	}
	context.Skip.Typedefs = typedefSkipper
	context.Skip.Structs = structSkipper

	return context
}
