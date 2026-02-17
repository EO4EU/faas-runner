package payload

import (
	"eo4eu.eu/faas-runner/src/config"
	"eo4eu.eu/faas-runner/src/utils"
	"path/filepath"
	"regexp"
)

func MatchPath(regexps [](*regexp.Regexp), path string) (int, bool) {
	for i, re := range regexps {
		if re == nil || re.MatchString(path) {
			continue
		}
		return i, true
	}
	return 0, false
}

// Since we don't know which output file(s) correspond to which input file,
// we try to match them by name to fill their metainfo
// This is BAD, but the user will *probably* use the input filename as-is
// when constructing output filenames, so it *should* work most of the time
func TryFillMeta(inFiles []config.PathSpec, outPaths []string) []config.PathSpec {
	inFileRegexps := make([](*regexp.Regexp), len(inFiles))
	for i, inFile := range inFiles {
		re, err := regexp.Compile(utils.PathStem(inFile.Path))
		if err != nil {
			re = nil
		}
		inFileRegexps[i] = re
	}

	result := make([]config.PathSpec, len(outPaths))
	for i, outPath := range outPaths {
		if matchIdx, ok := MatchPath(inFileRegexps, outPath); ok {
			meta := make(map[string]any)
			for key, val := range inFiles[matchIdx].Meta {
				meta[key] = val
			}
			meta["path"] = outPath
			meta["filepath"] = outPath
			meta["id"] = filepath.Base(outPath)
			meta["ProductID"] = meta["id"]

			result[i] = config.PathSpec{
				Path: outPath,
				Meta: meta,
			}
		} else {
			defaultMeta := make(map[string]any)
			defaultMeta["path"] = outPath
			defaultMeta["filepath"] = outPath
			defaultMeta["id"] = filepath.Base(outPath)
			defaultMeta["ProductID"] = defaultMeta["id"]

			result[i] = config.PathSpec{
				Path: outPath,
				Meta: defaultMeta,
			}
		}
	}
	return result
}
