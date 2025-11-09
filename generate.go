package main

import (
	"encoding/json"
	"flag"
	"html/template"
	"log"
	"os"
	"path/filepath"
)

func process(domain, listPath, buildDir string) error {
	const tmplText = `<!DOCTYPE html>
<html>
    <head>
        <meta name="go-import" content="{{.Domain}}/{{.Project}} git https://git.sr.ht/~foosoft/{{.Project}}">
        <meta http-equiv="refresh" content="0; url=https://git.sr.ht/~foosoft/{{.Project}}">
  	</head>
  	<body>
    	Redirecting to <a href="https://git.sr.ht/~foosoft/{{.Project}}">https://git.sr.ht/~foosoft/{{.Project}}</a>
  	</body>
</html>
`

	data, err := os.ReadFile(listPath)
	if err != nil {
		return err
	}

	var projects []string
	if err := json.Unmarshal(data, &projects); err != nil {
		return err
	}

	tmpl, err := template.New("index").Parse(tmplText)
	if err != nil {
		return err
	}

	for _, project := range projects {
		projectDir := filepath.Join(buildDir, project)
		if err := os.MkdirAll(projectDir, 0755); err != nil {
			return err
		}

		fp, err := os.Create(filepath.Join(projectDir, "index.html"))
		if err != nil {
			return err
		}
		defer fp.Close()

		err = tmpl.Execute(fp, map[string]string{
			"Domain":  domain,
			"Project": project,
		})
	}

	return nil
}

func main() {
	var (
		domain   = flag.String("domain", "go.foosoft.net", "Domain name")
		listPath = flag.String("listPath", "projects.json", "Project list path")
		buildDir = flag.String("buildDir", "build", "Build directory")
	)

	flag.Parse()

	if err := process(*domain, *listPath, *buildDir); err != nil {
		log.Fatal(err)
	}
}
