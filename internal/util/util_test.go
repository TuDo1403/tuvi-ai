package util_test

import (
	"os"
	"reflect"
	"testing"
	"tuvi/internal/util"

	"github.com/openai/openai-go"
)

func TestJsonObj2KeyValueMap(t *testing.T) {
	filePath := "../../data/tag/latest/6-sao.json"
	obj, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}

	t.Logf("File content: %s", string(obj))

	var into map[string]openai.VectorStoreFileUpdateParamsAttributeUnion
	err = util.JsonObj2KeyValueMap(obj, &into)
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}
	if len(into) == 0 {
		t.Fatalf("Expected non-empty map, got empty map")
	}
	testKeys := []string{
		"topic",
		"sub_category",
		"keywords",
		"main_substars",
		"Phá Toái_nature",
		"Phá Toái_effects",
		"Văn Tinh_nature",
		"Văn Tinh_effects",
		"Đường Phù_nature",
		"Đường Phù_effects",
		"Thiên Trù_nature",
		"Thiên Trù_effects",
		"Lưu Hà_nature",
		"Lưu Hà_effects",
		"summary",
	}

	for _, key := range testKeys {
		if _, ok := into[key]; !ok {
			t.Errorf("Key %s not found in map", key)
		}
	}
	if len(into) != len(testKeys) {
		t.Errorf("Expected %d keys, got %d", len(testKeys), len(into))
	}
	if len(into) == 0 {
		t.Errorf("Expected non-empty map, got empty map")
	}
}

func TestCompareArray(t *testing.T) {
	tests := []struct {
		a        []int
		b        []int
		expected bool
	}{
		{
			a:        []int{1, 2, 3},
			b:        []int{3, 2, 1},
			expected: true,
		},
		{
			a:        []int{1, 2, 3},
			b:        []int{4, 5, 6},
			expected: false,
		},
	}

	for _, test := range tests {
		result := util.All(test.a, test.b)
		if result != test.expected {
			t.Errorf("Compare(%v, %v) = %v; want %v", test.a, test.b, result, test.expected)
		}
	}
}

func TestCombine(t *testing.T) {
	tests := []struct {
		input    []int
		r        int
		expected [][]int
	}{
		{
			input:    []int{1, 2, 3},
			r:        2,
			expected: [][]int{{1, 2}, {1, 3}, {2, 3}},
		},
		{
			input:    []int{1, 2, 3, 4},
			r:        3,
			expected: [][]int{{1, 2, 3}, {1, 2, 4}, {1, 3, 4}, {2, 3, 4}},
		},
	}

	for _, test := range tests {
		result := util.Combine(test.input, test.r)
		if !reflect.DeepEqual(result, test.expected) {
			t.Errorf("Combine(%v, %d) = %v; want %v", test.input, test.r, result, test.expected)
		}
	}
}
