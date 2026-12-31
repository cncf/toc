package main

import (
	"fmt"
	"strings"
	"testing"
)

const committeesYAML = `
committees:
  - id: toc
    type: toc
    teams:
      - name: members
        members:
          - {github: tina, liaison: [tag-red, tag-blue], start: 2024-03-04, end: 2026-03-04}
          - {github: tina, liaison: [tag-red], start: 2026-03-04, end: 2028-03-04}
      - name: alternates
        members:
          - {github: Abe, liaison: [tag-red, tcg-green], start: 2026-05-12, end: 2027-05-12}
          - {github: otto, liaison: [tag-blue], start: 2026-05-12, end: 2027-05-12}
      - name: emeritus
        emeritus: true
        members:
          - {github: olga, liaison: [tag-red], start: 2022-03-04, end: 2024-03-04}
  - id: tag-red
    type: tag
    teams:
      - name: chairs
        members:
          - {github: Cleo, start: 2026-06-09, end: 2028-06-30}
      - name: tech-leads
        members:
          - {github: theo, start: 2024-07-07, end: 2026-07-06}
          - {github: theo, start: 2026-07-07, end: 2028-07-06}
          - {github: ines, start: 2026-07-07}
      - name: emeritus-chairs
        emeritus: true
        members:
          - {github: olga, start: 2024-06-09, end: 2026-06-30}
  - id: tag-blue
    type: tag
    teams:
      - name: chairs
        members:
          - {github: pia, start: 2026-06-09, end: 2028-06-30}
      - name: tech-leads
        members:
          - {github: tina, start: 2026-06-09, end: 2028-06-30}
`

// The chairs match committees.yaml. The tech leads and the liaisons are behind.
const tagsYAML = `tags:
  - dir: tag-red
    leadership:
      chairs:
        - github: cleo
          lfx_id:
          name: Cleo
          company: Acme
          email:
          term:
            start: "2026-06-09"
            end: "2028-06-30"
      tech_leads:
        - github: theo
          name: Theo
          company:
          term:
            start: "2024-07-07"
            end: "2026-07-06"
        - github: pia
          name: Pia
          term:
            start: "2024-07-07"
            end: "2026-07-06"
    meetings:
      - description: Weekly
    contact:
      slack: C1
      toc_liaison:
        - github: tina
          name: Tina
    tag_subprojects:
      - dir: scarlet
        leadership:
          subproject_leads:
            - github: sam
              name: Sam
  - dir: tag-old
    leadership:
      chairs:
        - {github: otto, name: Otto, company: Olde}
      tech_leads:
toc_subprojects:
  - dir: mentoring
`

// addTAG returns the change that adds tag-blue, with pairs of changes to its text.
func addTAG(pairs ...string) []string {
	return []string{"toc_subprojects:\n", strings.NewReplacer(pairs...).Replace(`  - dir: tag-blue
    leadership:
      chairs: []
      tech_leads: []
    contact:
      toc_liaison: []
toc_subprojects:
`)}
}

// Three people who have another role in the other TAGs.
const (
	newChair    = `chairs: [{github: pia, name: Pia, term: {start: "2026-06-09", end: "2028-06-30"}}]`
	newTechLead = `tech_leads: [{github: tina, name: Tina, company: Acme, term: {start: "2026-06-09", end: "2028-06-30"}}]`
	newLiaison  = `toc_liaison: [{github: otto, name: Otto}]`
)

func TestCheck(t *testing.T) {
	const (
		wantTechLeads = `        - github: theo
          name: Theo
          company:
          term:
            start: "2026-07-07"
            end: "2028-07-06"
        - github: Ines
          name: Ines
          term:
            start: "2026-07-07"
`
		oldTAG = `  - dir: tag-old
    leadership:
      chairs:
        - {github: otto, name: Otto, company: Olde}
      tech_leads:
`
	)
	theo := tagsYAML[strings.Index(tagsYAML, "        - github: theo"):strings.Index(tagsYAML, "        - github: pia")]
	pia := tagsYAML[strings.Index(tagsYAML, "        - github: pia"):strings.Index(tagsYAML, "    meetings:")]

	for _, tc := range []struct {
		name      string
		change    []string // pairs of old and new text
		generated []string // the same, for what automation wrote
		want      []string
	}{
		{name: "nothing changed"},
		{name: "other fields", change: []string{"lfx_id:", "lfx_id: x1", "email:", "email: x@example.com", "Weekly", "Monthly", "C1", "C2"}},
		{name: "subproject leads", change: []string{"github: sam", "github: sue"}},
		{name: "other order", change: []string{theo + pia, pia + theo}},
		{name: "same as committees.yaml", change: []string{theo + pia, wantTechLeads}},
		{name: "liaison from committees.yaml", change: []string{"      toc_liaison:\n", "      toc_liaison:\n        - github: abe\n          name: Abe\n"}},
		{
			name:   "chair added",
			change: []string{"      chairs:\n        - github: cleo", "      chairs:\n        - github: zoe\n        - github: cleo"},
			want:   []string{`5: tag-red, chairs: committees.yaml does not list "zoe" here. Change https://github.com/cncf/.project/blob/main/committees.yaml first.`},
		},
		{
			name:   "former chair added",
			change: []string{"      chairs:\n        - github: cleo", "      chairs:\n        - github: olga\n        - github: cleo"},
			want:   []string{`5: tag-red, chairs: committees.yaml does not list "olga" here.`},
		},
		{
			name:   "chair replaced",
			change: []string{"github: cleo", "github: zoe"},
			want: []string{
				`5: tag-red, chairs: committees.yaml also lists "Cleo" here.`,
				`5: tag-red, chairs: committees.yaml does not list "zoe" here.`,
			},
		},
		{
			name:   "tech leads only partly updated",
			change: []string{pia, ""},
			want: []string{
				`14: tag-red, tech leads: committees.yaml also lists "ines" here.`,
				`14: tag-red, tech leads: committees.yaml has the term "2026-07-07" to "2028-07-06" for "theo".`,
			},
		},
		{
			name:   "term changed",
			change: []string{`"2028-06-30"`, `"2030-06-30"`},
			want:   []string{`5: tag-red, chairs: committees.yaml has the term "2026-06-09" to "2028-06-30" for "cleo".`},
		},
		{
			name:   "someone listed twice",
			change: []string{theo + pia, wantTechLeads + wantTechLeads[:strings.Index(wantTechLeads, "        - github: Ines")]},
			want:   []string{`24: tag-red, tech leads: "theo" is listed twice.`},
		},
		{
			name:   "liaison removed",
			change: []string{"      toc_liaison:\n        - github: tina\n          name: Tina\n", ""},
			want: []string{
				`1: tag-red, TOC liaisons: committees.yaml also lists "Abe" here.`,
				`1: tag-red, TOC liaisons: committees.yaml also lists "tina" here.`,
			},
		},
		{
			name:   "company changed",
			change: []string{"Acme", "Initech"},
			want:   []string{`5: tag-red, chairs: the name and company of "cleo" come from their LFX profile.`},
		},
		{
			name:   "liaison renamed",
			change: []string{"name: Tina", "name: Tina T."},
			want:   []string{`30: tag-red, TOC liaisons: the name and company of "tina" come from their LFX profile.`},
		},
		{name: "company changed by automation", change: []string{"Acme", "Initech"}, generated: []string{"Acme", "Initech"}},
		{
			name:      "company changed after automation",
			change:    []string{"Acme", "Hooli"},
			generated: []string{"Acme", "Initech"},
			want:      []string{`5: tag-red, chairs: the name and company of "cleo" come from their LFX profile.`},
		},
		{
			name:      "automation is behind",
			change:    []string{`"2028-06-30"`, `"2030-06-30"`},
			generated: []string{`"2028-06-30"`, `"2030-06-30"`},
			want:      []string{`5: tag-red, chairs: committees.yaml has the term "2026-06-09" to "2028-06-30" for "cleo". It changed after this pull request was generated.`},
		},
		{
			name:      "term changed after automation",
			change:    []string{`"2028-06-30"`, `"2030-06-30"`, "Acme", "Initech"},
			generated: []string{"Acme", "Initech"},
			want:      []string{`5: tag-red, chairs: committees.yaml has the term "2026-06-09" to "2028-06-30" for "cleo". Change https://github.com/`},
		},
		{name: "automation undone by hand", generated: []string{"Acme", "Initech"}},
		{name: "new TAG without leaders", change: addTAG()},
		{
			name:   "new TAG with other leaders",
			change: addTAG("chairs: []", "chairs: [{github: zoe}]"),
			want: []string{
				`45: tag-blue, chairs: committees.yaml also lists "pia" here.`,
				`45: tag-blue, chairs: committees.yaml does not list "zoe" here.`,
			},
		},
		{
			name:   "known people in new roles",
			change: addTAG("chairs: []", newChair, "tech_leads: []", newTechLead, "toc_liaison: []", newLiaison),
		},
		{
			name: "known people renamed in new roles",
			change: addTAG("chairs: []", strings.Replace(newChair, "Pia", "Pia P.", 1),
				"tech_leads: []", strings.Replace(newTechLead, "Tina", "Tina T.", 1),
				"toc_liaison: []", strings.Replace(newLiaison, "Otto", "Otto O.", 1)),
			want: []string{
				`45: tag-blue, chairs: the name and company of "pia" come from their LFX profile.`,
				`46: tag-blue, tech leads: the name and company of "tina" come from their LFX profile.`,
				`48: tag-blue, TOC liaisons: the name and company of "otto" come from their LFX profile.`,
			},
		},
		{name: "TAG removed after committees.yaml", change: []string{oldTAG, ""}},
		{
			name:   "TAG removed before committees.yaml",
			change: []string{"dir: tag-red", "dir: tag-crimson", "github: cleo", "github: Cleo"},
			want: []string{
				`1: tag-red, TOC liaisons: committees.yaml also lists "Abe" here.`,
				`1: tag-red, TOC liaisons: committees.yaml also lists "tina" here.`,
				`1: tag-red, chairs: committees.yaml also lists "Cleo" here.`,
				`1: tag-red, tech leads: committees.yaml also lists "ines" here.`,
				`1: tag-red, tech leads: committees.yaml also lists "theo" here.`,
				`5: tag-crimson, chairs: committees.yaml does not list "Cleo" here.`,
				`14: tag-crimson, tech leads: committees.yaml does not list "theo" here.`,
				`20: tag-crimson, tech leads: committees.yaml does not list "pia" here.`,
				`30: tag-crimson, TOC liaisons: committees.yaml does not list "tina" here.`,
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var generated lists
			if tc.generated != nil {
				generated = parse(t, edit(t, tc.generated), parseTags)
			}
			got := check(parse(t, tagsYAML, parseTags), parse(t, edit(t, tc.change), parseTags), parse(t, committeesYAML, parseCommittees), generated)
			if len(got) != len(tc.want) {
				t.Errorf("got %d problems, want %d", len(got), len(tc.want))
			}
			for i, p := range got {
				line := fmt.Sprintf("%d: %s", p.line, p.text)
				if i >= len(tc.want) || !strings.HasPrefix(line, tc.want[i]) {
					t.Errorf("unexpected problem %s", line)
				}
			}
		})
	}
}

// edit applies pairs of old and new text to the fixture.
func edit(t *testing.T, pairs []string) string {
	t.Helper()
	for i := 0; i < len(pairs); i += 2 {
		if strings.Count(tagsYAML, pairs[i]) != 1 {
			t.Fatalf("%q is not in the fixture exactly once", pairs[i])
		}
	}
	return strings.NewReplacer(pairs...).Replace(tagsYAML)
}

func parse(t *testing.T, text string, f func([]byte) (lists, error)) lists {
	t.Helper()
	out, err := f([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestUnusableFiles(t *testing.T) {
	for name, tc := range map[string]struct {
		text  string
		parse func([]byte) (lists, error)
	}{
		"empty tags.yaml":           {"", parseTags},
		"no TAGs":                   {"tags: []", parseTags},
		"TAG without a dir":         {"tags: [{name: Red}]", parseTags},
		"two TAGs with one dir":     {"tags: [{dir: tag-red}, {dir: tag-red}]", parseTags},
		"chairs are not a list":     {"tags: [{dir: tag-red, leadership: {chairs: {github: cleo}}}]", parseTags},
		"empty committees.yaml":     {"", parseCommittees},
		"error page":                {"<html>\n<body>Not found</body>\n</html>", parseCommittees},
		"no TOC":                    {strings.Replace(committeesYAML, "type: toc", "type: board", 1), parseCommittees},
		"teams under another name":  {strings.ReplaceAll(committeesYAML, "teams:", "groups:"), parseCommittees},
		"chairs under another name": {strings.ReplaceAll(committeesYAML, "name: chairs", "name: co-chairs"), parseCommittees},
	} {
		if _, err := tc.parse([]byte(tc.text)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestAnnotationStaysOnOneLine(t *testing.T) {
	got := problem{line: 7, text: "100%\n::set-output name=a::b"}.annotation("tags.yaml")
	want := "::error file=tags.yaml,line=7,title=TAG leadership::100%25%0A::set-output name=a::b"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
