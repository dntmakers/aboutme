package resumeclaim

import (
	"bytes"
	"encoding/json"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/proposal"
)

type Target struct {
	Entry    string
	Headline bool
}

func (t Target) writes(owner string) bool {
	return t.Entry != "" && owner == t.Entry || t.Headline && owner == headlineOwner
}

type ResumeUpdate struct {
	Stored      schema.Resume
	Previous    []proposal.Change
	Claims      json.RawMessage
	Sequence    int64
	Next        []proposal.MergedChange
	ViewChanged bool
	Source      *Source
	Target      Target
}

func ForResume(stored schema.Resume, changes []proposal.Change, raw json.RawMessage, sequence int64) ([]Claim, error) {
	held, ok := decode(raw)
	if ok && held.Sequence == sequence {
		return held.Claims, nil
	}
	texts, err := readResume(stored)
	if err != nil {
		return nil, err
	}
	sources := byIdentity(held.Claims)
	var out []Claim
	for _, change := range changes {
		for _, part := range change.Parts {
			for _, claim := range texts.detect(part) {
				claim.Source = sources[claim.identity()].Source
				out = append(out, claim)
			}
		}
	}
	return ordered(out), nil
}

func UpdateResume(in ResumeUpdate) ([]Claim, error) {
	previous, err := ForResume(in.Stored, in.Previous, in.Claims, in.Sequence)
	if err != nil {
		return nil, err
	}
	texts, err := readResume(in.Stored)
	if err != nil {
		return nil, err
	}
	results := map[string]json.RawMessage{}
	for _, change := range in.Previous {
		for _, part := range change.Parts {
			results[part.Key] = part.Result
		}
	}
	old, oldByPart := byIdentity(previous), map[string][]Claim{}
	for _, claim := range previous {
		oldByPart[claim.Part] = append(oldByPart[claim.Part], claim)
	}
	attach := !in.ViewChanged && in.Source != nil
	written := map[identity]bool{}
	var out []Claim
	for _, change := range in.Next {
		for _, part := range change.Parts {
			result, had := results[part.Key]
			same := had && bytes.Equal(result, part.Result)
			var detected []Claim
			if !same || attach {
				detected = texts.detect(part)
			}
			for _, claim := range detected {
				if in.Target.writes(claim.owner) {
					written[claim.identity()] = true
				}
			}
			if same {
				out = append(out, oldByPart[part.Key]...)
				continue
			}
			for _, claim := range detected {
				if before, held := old[claim.identity()]; held {
					claim.Source = before.Source
				} else {
					claim.Source = in.Source
				}
				out = append(out, claim)
			}
		}
	}
	out = ordered(out)
	if attach {
		for i := range out {
			if out[i].Source == nil && written[out[i].identity()] {
				out[i].Source = in.Source
			}
		}
	}
	markTouched(in.Next, previous, out)
	return out, nil
}

func markTouched(next []proposal.MergedChange, previous, claims []Claim) {
	differs := map[string]bool{}
	compare := func(from, against []Claim) {
		held := byIdentity(against)
		for _, claim := range from {
			other, ok := held[claim.identity()]
			if !ok || !sameSource(other.Source, claim.Source) {
				differs[claim.Part] = true
			}
		}
	}
	compare(previous, claims)
	compare(claims, previous)
	for i, change := range next {
		for _, part := range change.Parts {
			if differs[part.Key] {
				next[i].Touched = true
			}
		}
	}
}

func sameSource(a, b *Source) bool {
	return a == b || a != nil && b != nil && *a == *b
}

func Unsourced(changes []proposal.MergedChange, claims []Claim) []Item {
	var parts []string
	for _, change := range changes {
		if change.Touched {
			parts = append(parts, change.Keys()...)
		}
	}
	var out []Item
	for _, item := range Items(claims, parts) {
		if item.Source == nil {
			out = append(out, item)
		}
	}
	return out
}

type ProjectUpdate struct {
	Stored     project.Document
	Claims     json.RawMessage
	Sequence   int64
	Previous   *project.Document
	Next       project.Document
	SameResult bool
	Source     *Source
}

func ForProject(stored project.Document, proposed *project.Document, raw json.RawMessage, sequence int64) []Claim {
	held, ok := decode(raw)
	if ok && held.Sequence == sequence {
		return held.Claims
	}
	if proposed == nil {
		return nil
	}
	sources := byIdentity(held.Claims)
	out := detectProject(stored, *proposed)
	for i := range out {
		out[i].Source = sources[out[i].identity()].Source
	}
	return ordered(out)
}

func UpdateProject(in ProjectUpdate) (claims []Claim, changed bool) {
	previous := ForProject(in.Stored, in.Previous, in.Claims, in.Sequence)
	old := byIdentity(previous)
	out := detectProject(in.Stored, in.Next)
	for i := range out {
		out[i].Source = in.Source
		if before, held := old[out[i].identity()]; held && (before.Source != nil || !in.SameResult) {
			out[i].Source = before.Source
		}
	}
	out = ordered(out)
	if len(out) != len(previous) {
		return out, true
	}
	for _, claim := range out {
		if before, held := old[claim.identity()]; !held || !sameSource(before.Source, claim.Source) {
			return out, true
		}
	}
	return out, false
}
