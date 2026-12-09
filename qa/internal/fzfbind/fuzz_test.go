package fzfbind

import "testing"

func FuzzReadOfABindSpecification(f *testing.F) {
	for _, seed := range []string{
		"ctrl-x:execute(rm {})",
		"ctrl-a:accept,ctrl-b:abort",
		"enter:become(x {})+abort",
		"change:reload(ls)",
		"ctrl-o:execute[a]+execute{b}",
		"ctrl-o:execute(a",
		"x:execute(a)b,",
		":",
		",",
		"",
		"a:b:c",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, spec string) {
		bindings, open, err := Read(spec)
		if err != nil {
			if bindings != nil || open != "" {
				t.Fatalf("a refused spec %q gave %+v, %q", spec, bindings, open)
			}
			return
		}
		for _, b := range bindings {
			if b.Trigger == "" {
				t.Fatalf("%q has a binding with no trigger: %+v", spec, bindings)
			}
		}
	})
}
