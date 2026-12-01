package release

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// The addresses of the two schemas. The site of kit serves a copy of each at
// this address.
const (
	IndexSchema     = "https://kit.platform-kit.org/schemas/release.schema.json"
	PackagingSchema = "https://kit.platform-kit.org/schemas/packaging.schema.json"
)

//go:embed schema/*.schema.json
var schemaFiles embed.FS

// SchemaFiles are the files of the schemas, by their file name.
func SchemaFiles() map[string][]byte {
	out := map[string][]byte{}
	for _, name := range []string{"release.schema.json", "packaging.schema.json"} {
		data, err := schemaFiles.ReadFile("schema/" + name)
		if err != nil {
			panic(err)
		}
		out[name] = data
	}
	return out
}

var (
	compileOnce sync.Once
	compiled    map[string]*jsonschema.Schema
	compileErr  error
)

func schemas() (map[string]*jsonschema.Schema, error) {
	compileOnce.Do(func() {
		c := jsonschema.NewCompiler()
		c.AssertFormat()
		files := SchemaFiles()
		for name, url := range map[string]string{"release.schema.json": IndexSchema, "packaging.schema.json": PackagingSchema} {
			doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(files[name]))
			if err != nil {
				compileErr = fmt.Errorf("schema %s: %w", name, err)
				return
			}
			if err := c.AddResource(url, doc); err != nil {
				compileErr = fmt.Errorf("schema %s: %w", name, err)
				return
			}
		}
		compiled = map[string]*jsonschema.Schema{}
		for _, url := range []string{IndexSchema, PackagingSchema} {
			s, err := c.Compile(url)
			if err != nil {
				compileErr = err
				return
			}
			compiled[url] = s
		}
	})
	return compiled, compileErr
}

// Validate checks a document against one of the two schemas. doc is a value
// of plain JSON types, or a Go value that encoding/json can write.
func Validate(schema string, doc any) error {
	all, err := schemas()
	if err != nil {
		return err
	}
	s, ok := all[schema]
	if !ok {
		return fmt.Errorf("no schema %s", schema)
	}
	v, err := toJSONValue(doc)
	if err != nil {
		return err
	}
	if err := s.Validate(v); err != nil {
		return fmt.Errorf("the document does not match the schema %s:\n%w", schema, err)
	}
	return nil
}

// ValidateIndexJSON checks the bytes of a release.json file.
func ValidateIndexJSON(data []byte) error {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("release.json is not JSON: %w", err)
	}
	if err := Validate(IndexSchema, doc); err != nil {
		return err
	}
	var idx Index
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(&idx)
}
