package release

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

// PackagingFile is the file in the repository root where a component states
// what its package needs. The schema is schema/packaging.schema.json.
const PackagingFile = "packaging.yaml"

// Packaging is packaging.yaml: the relations of the package of a component.
// The site maps each name to the name of each distribution.
type Packaging struct {
	Requires   []Relation `json:"requires" yaml:"requires"`
	Recommends []Relation `json:"recommends" yaml:"recommends"`
}

// Relation is one package that the package needs or recommends.
type Relation struct {
	Name string `json:"name" yaml:"name"`
	// Version is a minimum or an exact version, for example ">= 0.3.0", or
	// empty for any version.
	Version string `json:"version,omitempty" yaml:"version,omitempty"`
}

// ReadPackaging reads and validates packaging.yaml. It returns nil and no
// error when the file is not there.
func ReadPackaging(file string) (*Packaging, error) {
	data, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var doc any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if doc == nil {
		doc = map[string]any{}
	}
	if err := Validate(PackagingSchema, doc); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	var p Packaging
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&p); err != nil && err.Error() != "EOF" {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if p.Requires == nil {
		p.Requires = []Relation{}
	}
	if p.Recommends == nil {
		p.Recommends = []Relation{}
	}
	return &p, nil
}

// toJSONValue turns a value into the plain JSON values that the schema
// validator reads.
func toJSONValue(v any) (any, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	return out, dec.Decode(&out)
}
