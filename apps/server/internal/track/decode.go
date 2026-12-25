package track

import (
	"bytes"
	"encoding/json"
	"fmt"

	"danny.vn/aboutme/apps/server/internal/api"
)

func Decode(raw []byte, target *Content) error {
	if err := api.CheckJSONShape(raw, requestShape()); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return ErrInvalid
	}
	return nil
}

func requestShape() *api.JSONShape {
	text := &api.JSONShape{Kind: api.JSONString}
	link := &api.JSONShape{Fields: map[string]*api.JSONShape{"url": text, "label": text}, Required: []string{"url"}}
	return &api.JSONShape{Fields: map[string]*api.JSONShape{
		"date": text, "kind": text, "title": text, "body": text,
		"technologies": {Items: text},
		"links":        {Items: link},
		"projectId":    {Kind: api.JSONString, Nullable: true},
	}, Required: []string{"date", "kind", "title"}}
}
