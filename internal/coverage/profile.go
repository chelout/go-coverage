package coverage

import (
	"fmt"
	"slices"
	"strings"

	"go.uber.org/zap"
	"golang.org/x/tools/cover"
)

func parseProfiles(log *zap.Logger, paths []string) ([]*cover.Profile, error) {
	var result []*cover.Profile

	for _, path := range paths {
		profiles, err := cover.ParseProfiles(path)
		if err != nil {
			return nil, fmt.Errorf("parsing profile file: %w", err)
		}

		if result == nil {
			result = profiles
			continue
		}

		result, err = mergeProfiles(log, result, profiles)
		if err != nil {
			return nil, fmt.Errorf("merging profiles: %w", err)
		}
	}

	slices.SortFunc(result, func(a, b *cover.Profile) int {
		return strings.Compare(a.FileName, b.FileName)
	})

	return result, nil
}

func mergeProfiles(log *zap.Logger, a, b []*cover.Profile) ([]*cover.Profile, error) {
	for _, pb := range b {
		if idx, found := findProfileForFile(a, pb.FileName); found {
			m, err := mergeSameFileProfile(log, a[idx], pb)
			if err != nil {
				return nil, err
			}

			a[idx] = m
		} else {
			a = append(a, pb)
		}
	}

	return a, nil
}

func findProfileForFile(profiles []*cover.Profile, file string) (int, bool) {
	for i, p := range profiles {
		if p.FileName == file {
			return i, true
		}
	}

	return -1, false
}

func mergeSameFileProfile(log *zap.Logger, ap, bp *cover.Profile) (*cover.Profile, error) {
	if len(ap.Blocks) != len(bp.Blocks) {
		log.Debug("inconsistent profile length",
			zap.String("a-file", ap.FileName),
			zap.String("b-file", bp.FileName),
			zap.Int("a-len", len(ap.Blocks)),
			zap.Int("b-len", len(bp.Blocks)),
		)

		return nil, fmt.Errorf("inconsistent profiles length [%q]", ap.FileName)
	}

	for i := range ap.Blocks {
		a, b := ap.Blocks[i], bp.Blocks[i]

		if b.StartLine == a.StartLine &&
			b.StartCol == a.StartCol &&
			b.EndLine == a.EndLine &&
			b.EndCol == a.EndCol &&
			b.NumStmt == a.NumStmt {
			ap.Blocks[i].Count = max(a.Count, b.Count)
		} else {
			log.Debug("inconsistent profile data",
				zap.String("a-file", ap.FileName),
				zap.String("b-file", bp.FileName),
				zap.Any("a-block", a),
				zap.Any("b-block", b),
			)

			return nil, fmt.Errorf("inconsistent profile data [%q]", ap.FileName)
		}
	}

	return ap, nil
}
