// Command leadership_check checks the chairs, tech leads and TOC liaisons of the
// TAGs in a changed tags.yaml. They are changed in committees.yaml in
// cncf/.project, so each list has to be the same as before the change, or the same
// as in committees.yaml. The rest of tags.yaml is not checked.
//
// Run it from the root of the repository:
//
//	go run ./generator/leadership_check -base old-tags.yaml -committees committees.yaml
package main

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	committeesURL = "https://github.com/cncf/.project/blob/main/committees.yaml"
	profileURL    = "https://openprofile.dev/"
)

func main() {
	basePath := flag.String("base", "", "tags.yaml from before the change")
	headPath := flag.String("head", "tags.yaml", "the changed tags.yaml")
	committeesPath := flag.String("committees", "", "committees.yaml from cncf/.project")
	generatedPath := flag.String("generated", "", "tags.yaml as automation wrote it from committees.yaml, if it did")
	flag.Parse()

	base, baseErr := load(*basePath, parseTags)
	head, headErr := load(*headPath, parseTags)
	committees, committeesErr := load(*committeesPath, parseCommittees)
	var generated lists
	var generatedErr error
	if *generatedPath != "" {
		generated, generatedErr = load(*generatedPath, parseTags)
	}

	var problems []problem
	if err := errors.Join(baseErr, headErr, committeesErr, generatedErr); err != nil {
		problems = []problem{{line: 1, text: err.Error()}}
	} else {
		problems = check(base, head, committees, generated)
	}
	for _, p := range problems {
		fmt.Println(p.annotation(*headPath))
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
	fmt.Println("The TAG leaders are unchanged or match committees.yaml.")
}

// list identifies one checked list: the people in one role of one TAG.
type list struct{ tag, role string }

const (
	chairs    = "chairs"
	techLeads = "tech leads"
	liaisons  = "TOC liaisons"
)

// lists holds the people in every checked list of a file.
type lists map[list][]person

// person is an entry of a list. Liaisons have no company and no term.
type person struct {
	GitHub  string `yaml:"github"`
	Name    string `yaml:"name"`
	Company string `yaml:"company"`
	Term    term   `yaml:"term"`

	line int // in tags.yaml
}

type term struct {
	Start string `yaml:"start"`
	End   string `yaml:"end"`
}

func (p *person) UnmarshalYAML(n *yaml.Node) error {
	type plain person
	p.line = n.Line
	return n.Decode((*plain)(p))
}

// find returns the entry of a person. GitHub ignores the case of handles.
func find(people []person, github string) (person, bool) {
	i := slices.IndexFunc(people, func(p person) bool { return strings.EqualFold(p.GitHub, github) })
	if i < 0 {
		return person{}, false
	}
	return people[i], true
}

// known returns the names that a person has in any list of the files, and the
// companies that they have as a liaison or as a leader. Liaisons have no company.
func known(github string, liaison bool, files ...lists) (names, companies []string) {
	for _, file := range files {
		for l, people := range file {
			p, ok := find(people, github)
			if !ok {
				continue
			}
			names = append(names, p.Name)
			if (l.role == liaisons) == liaison {
				companies = append(companies, p.Company)
			}
		}
	}
	return names, companies
}

func load(path string, parse func([]byte) (lists, error)) (lists, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out, err := parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return out, nil
}

func parseTags(data []byte) (lists, error) {
	var file struct {
		Tags []struct {
			Dir        string `yaml:"dir"`
			Leadership struct {
				Chairs    []person `yaml:"chairs"`
				TechLeads []person `yaml:"tech_leads"`
			} `yaml:"leadership"`
			Contact struct {
				Liaisons []person `yaml:"toc_liaison"`
			} `yaml:"contact"`
		} `yaml:"tags"`
	}
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	if len(file.Tags) == 0 {
		return nil, errors.New("no TAGs found")
	}
	out := make(lists)
	for _, t := range file.Tags {
		if _, used := out[list{t.Dir, chairs}]; used || t.Dir == "" {
			return nil, fmt.Errorf("every TAG needs its own dir, found %q", t.Dir)
		}
		out[list{t.Dir, chairs}] = t.Leadership.Chairs
		out[list{t.Dir, techLeads}] = t.Leadership.TechLeads
		out[list{t.Dir, liaisons}] = t.Contact.Liaisons
	}
	return out, nil
}

type member struct {
	GitHub  string   `yaml:"github"`
	Liaison []string `yaml:"liaison"`
	Start   string   `yaml:"start"`
	End     string   `yaml:"end"`
}

type team struct {
	Name     string   `yaml:"name"`
	Emeritus bool     `yaml:"emeritus"`
	Members  []member `yaml:"members"`
}

// current returns the current members of a team. Someone who is listed for several
// terms is returned once, with the latest term.
func (t team) current() []member {
	if t.Emeritus {
		return nil
	}
	var out []member
	for _, m := range t.Members {
		i := slices.IndexFunc(out, func(o member) bool { return strings.EqualFold(o.GitHub, m.GitHub) })
		if i < 0 {
			out = append(out, m)
		} else if m.Start > out[i].Start { // YYYY-MM-DD sorts as text
			out[i] = m
		}
	}
	return out
}

func parseCommittees(data []byte) (lists, error) {
	var file struct {
		Committees []struct {
			ID    string `yaml:"id"` // for a TAG, its dir in tags.yaml
			Type  string `yaml:"type"`
			Teams []team `yaml:"teams"`
		} `yaml:"committees"`
	}
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	out := make(lists)
	roles := make(map[string]bool)
	add := func(tag, role string, p person) {
		l := list{tag, role}
		if _, seen := find(out[l], p.GitHub); !seen {
			out[l] = append(out[l], p)
			roles[role] = true
		}
	}
	for _, c := range file.Committees {
		for _, t := range c.Teams {
			for _, m := range t.current() {
				p := person{GitHub: m.GitHub, Term: term{m.Start, m.End}}
				switch {
				case c.Type == "tag" && t.Name == "chairs":
					add(c.ID, chairs, p)
				case c.Type == "tag" && t.Name == "tech-leads":
					add(c.ID, techLeads, p)
				case c.Type == "toc":
					for _, id := range m.Liaison {
						add(id, liaisons, person{GitHub: m.GitHub})
					}
				}
			}
		}
	}
	// If the file ever changes shape, fail instead of reading it as "no leaders".
	if len(roles) != 3 {
		return nil, errors.New("no chairs, tech leads or TOC liaisons found")
	}
	return out, nil
}

// check returns what is wrong with the change from base to head. generated is
// tags.yaml as automation wrote it for this change, or nil.
func check(base, head, committees, generated lists) []problem {
	var problems []problem
	report := func(l list, line int, format string, args ...any) {
		text := fmt.Sprintf(format, args...)
		problems = append(problems, problem{line, fmt.Sprintf("%s, %s: %s", l.tag, l.role, text)})
	}

	for l := range base {
		if _, ok := head[l]; !ok {
			head[l] = nil // the TAG was removed
		}
	}
	for l, people := range head {
		if !sameLeaders(base[l], people) {
			advice := "Change " + committeesURL + " first. tags.yaml has to match it."
			if written, ok := generated[l]; ok && sameLeaders(written, people) {
				advice = "It changed after this pull request was generated. Automation will update the pull request."
			}
			for _, d := range differences(people, committees[l]) {
				report(l, d.line, "%s %s", d.text, advice)
			}
		}
		// committees.yaml has no names and companies, so those of a new leader
		// cannot be checked. Automation corrects them with its next update.
		for _, p := range people {
			names, companies := known(p.GitHub, l.role == liaisons, base, generated)
			if edited(names, p.Name) || edited(companies, p.Company) {
				report(l, p.line, "the name and company of %q come from their LFX profile. Change them at %s.", p.GitHub, profileURL)
			}
		}
	}
	slices.SortFunc(problems, func(a, b problem) int {
		return cmp.Or(cmp.Compare(a.line, b.line), cmp.Compare(a.text, b.text))
	})
	return problems
}

// edited reports whether a value is not one of the known ones, if there are any.
func edited(known []string, value string) bool {
	return len(known) > 0 && !slices.Contains(known, value)
}

// sameLeaders reports whether two lists hold the same people for the same terms.
func sameLeaders(a, b []person) bool {
	keys := func(people []person) []string {
		var out []string
		for _, p := range people {
			out = append(out, strings.ToLower(p.GitHub)+" "+p.Term.String())
		}
		slices.Sort(out)
		return out
	}
	return slices.Equal(keys(a), keys(b))
}

// differences returns how a list in tags.yaml differs from committees.yaml.
func differences(people, want []person) []problem {
	var out []problem
	add := func(line int, format string, args ...any) {
		out = append(out, problem{line, fmt.Sprintf(format, args...)})
	}
	for i, p := range people {
		w, listed := find(want, p.GitHub)
		_, twice := find(people[:i], p.GitHub)
		switch {
		case twice:
			add(p.line, "%q is listed twice.", p.GitHub)
		case !listed:
			add(p.line, "committees.yaml does not list %q here.", p.GitHub)
		case p.Term != w.Term:
			add(p.line, "committees.yaml has the term %s for %q.", w.Term, p.GitHub)
		}
	}
	for _, w := range want {
		if _, ok := find(people, w.GitHub); !ok {
			line := 1
			if len(people) > 0 {
				line = people[0].line
			}
			add(line, "committees.yaml also lists %q here.", w.GitHub)
		}
	}
	return out
}

func (t term) String() string { return fmt.Sprintf("%q to %q", t.Start, t.End) }

type problem struct {
	line int // in tags.yaml
	text string
}

// annotation returns the workflow command that shows the problem in the pull
// request. The text may quote anything from tags.yaml, so it is escaped.
func (p problem) annotation(path string) string {
	text := strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(p.text)
	return fmt.Sprintf("::error file=%s,line=%d,title=TAG leadership::%s", path, p.line, text)
}
