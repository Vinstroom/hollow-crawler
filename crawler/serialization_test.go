package crawler

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestJSONSerializer_Serialize.Deserialize tests serialization and deserialization of JSONSerializer.
func TestJSONSerializer_Serialize(t *testing.T) {
	// Arrange
 type testStruct struct {
	Field1 string `json:"field1"`
	Field2 int    `json:"field2"`
 }
 obj := testStruct{Field1: "test", Field2: 123}
 s := NewJSONSerializer(testStruct{})(obj)

 // Act
 bytes, err := s.Serialize()
 assert.NoError(t, err)

 // Assert
 var expectedObj testStruct
 assert.JSONEq(t, bytes, []byte(`{"field1":"test","field2":123}`))

 // Arrange for deserialization test
 s.loaded = false

 // Act
 err = s.Deserialize(bytes)
 assert.NoError(t, err)

 // Assert
 assert.Equal(t, expectedObj, *s.obj)
}

func TestJSONSerializer_LoadSaveToFile(t *testing.T) {
	// Arrange
	filePath := "testdata/test.json"
	type testStruct struct {
		Field1 string `json:"field1"`
		Field2 int    `json:"field2"`
	}
	obj := testStruct{Field1: "test", Field2: 123}
	s := NewJSONSerializer(testStruct{})(obj)

 // Act - Load
	err := s.LoadFromFile(filePath)
	assert.NoError(t, err)
	assert.Equal(t, obj, *s.obj)

 // Act - Save
	err = s.SaveToFile(filePath)
	assert.NoError(t, err)

 // Assert - Load
	s = NewJSONSerializer(testStruct{})()
	err = s.LoadFromFile(filePath)
	assert.NoError(t, err)
	assert.Equal(t, obj, *s.obj)
}
