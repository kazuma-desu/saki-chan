package library

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"app/media"
	"app/models"
)

type ParsedName struct {
	Title    string
	Kind     models.WorkKind
	Number   *float64
	Language string
	Year     int
	Circle   string
	Artist   string
}

var (
	leadingGroup = regexp.MustCompile(`^\s*\[([^\]]+)\]\s*`)
	circleArtist = regexp.MustCompile(`^(.*?)\s*\(([^)]+)\)\s*$`)
	groups       = regexp.MustCompile(`\[([^\]]*)\]|\(([^)]*)\)|\{([^}]*)\}`)
	volumeRe     = regexp.MustCompile(`(?i)(?:^|[\s_\-.])(?:v|vol\.?|volume)\s*(\d+(?:\.\d+)?)`)
	chapterRe    = regexp.MustCompile(`(?i)(?:^|[\s_\-.])(?:c|ch\.?|chapter|#)\s*(\d+(?:\.\d+)?)`)
	trailingNum  = regexp.MustCompile(`\s(\d{1,4}(?:\.\d+)?)$`)
	yearRe       = regexp.MustCompile(`^(19|20)\d{2}$`)
	spaces       = regexp.MustCompile(`\s+`)
)

var languages = map[string]string{
	"english": "en", "eng": "en", "en": "en",
	"japanese": "ja", "jpn": "ja", "jp": "ja", "ja": "ja", "raw": "ja",
	"chinese": "zh", "zh": "zh", "korean": "ko", "kr": "ko", "ko": "ko",
	"spanish": "es", "es": "es", "french": "fr", "fr": "fr", "german": "de", "de": "de",
	"italian": "it", "portuguese": "pt", "russian": "ru", "indonesian": "id", "vietnamese": "vi",
}

func ParseName(name string) ParsedName {
	if media.IsArchive(name) {
		name = strings.TrimSuffix(name, filepath.Ext(name))
	}
	name = strings.ReplaceAll(name, "_", " ")

	var p ParsedName
	if m := leadingGroup.FindStringSubmatch(name); m != nil && !isTag(m[1]) {
		p.Circle = m[1]
		if ca := circleArtist.FindStringSubmatch(m[1]); ca != nil {
			p.Circle, p.Artist = strings.TrimSpace(ca[1]), strings.TrimSpace(ca[2])
		}
		name = name[len(m[0]):]
	}

	name = groups.ReplaceAllStringFunc(name, func(g string) string {
		inner := strings.TrimSpace(g[1 : len(g)-1])
		switch {
		case yearRe.MatchString(inner):
			p.Year, _ = strconv.Atoi(inner)
		case languages[strings.ToLower(inner)] != "":
			p.Language = languages[strings.ToLower(inner)]
		}
		return " "
	})

	p.Kind = models.OneShot
	cut := -1
	if loc := volumeRe.FindStringSubmatchIndex(name); loc != nil {
		p.Kind, p.Number, cut = models.Volume, number(name[loc[2]:loc[3]]), loc[0]
	} else if loc := chapterRe.FindStringSubmatchIndex(name); loc != nil {
		p.Kind, p.Number, cut = models.Chapter, number(name[loc[2]:loc[3]]), loc[0]
	} else if loc := trailingNum.FindStringSubmatchIndex(strings.TrimSpace(name)); loc != nil {
		p.Kind, p.Number, cut = models.Chapter, number(strings.TrimSpace(name)[loc[2]:loc[3]]), loc[0]
		name = strings.TrimSpace(name)
	}
	if cut >= 0 {
		name = name[:cut]
	}

	p.Title = clean(name)

	return p
}

func (p ParsedName) WorkKey() string {
	if p.Number == nil {
		return "oneshot:" + SeriesKey(p.Title)
	}

	return fmt.Sprintf("%s:%g", p.Kind, *p.Number)
}

func (p ParsedName) WorkTitle(fallback string) string {
	switch {
	case p.Number == nil && p.Title != "":
		return p.Title
	case p.Number == nil:
		return fallback
	case p.Kind == models.Volume:
		return fmt.Sprintf("Volume %g", *p.Number)
	default:
		return fmt.Sprintf("Chapter %g", *p.Number)
	}
}

func SeriesKey(title string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(title) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteRune(r)
			space = false
		default:
			space = true
		}
	}

	return b.String()
}

func SortTitle(title string) string {
	lower := strings.ToLower(title)
	for _, article := range []string{"the ", "a ", "an "} {
		if strings.HasPrefix(lower, article) {
			return strings.TrimSpace(lower[len(article):])
		}
	}

	return lower
}

func isTag(s string) bool {
	s = strings.TrimSpace(s)
	return yearRe.MatchString(s) || languages[strings.ToLower(s)] != ""
}

func number(s string) *float64 {
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}

	return &n
}

func clean(s string) string {
	s = spaces.ReplaceAllString(s, " ")

	return strings.Trim(s, " -_.,")
}
