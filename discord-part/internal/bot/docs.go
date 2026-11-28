package bot

import (
	"fmt"
	"io"
	"strings"
)

func CommandDocs(w io.Writer) error {
	c, err := loadCatalog()
	if err != nil {
		return err
	}
	var out strings.Builder
	out.WriteString("# Slash interaction arguments\n\nGenerated from the command catalogue with `liulianbot commands`.\n")
	group := ""
	for _, s := range c.list {
		if s.Group != group {
			group = s.Group
			fmt.Fprintf(&out, "\n## %s\n\n| Command | Options |\n| --- | --- |\n", group)
		}
		for name, options := range s.invocations {
			var opts []string
			for _, o := range options {
				required := "optional"
				if o.Required {
					required = "required"
				}
				v := fmt.Sprintf("`%s` (%s, %s)", o.Name, o.Type, required)
				if len(o.Choices) > 0 {
					v += " · " + strings.Join(o.Choices, ", ")
				}
				opts = append(opts, v)
			}
			fmt.Fprintf(&out, "| `/%s` | %s |\n", name, strings.Join(opts, "<br>"))
		}
	}
	_, err = io.WriteString(w, out.String())
	return err
}
