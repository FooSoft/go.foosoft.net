package main

import (
	"encoding/json"
	"flag"
	"html/template"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const tmplText = `<!DOCTYPE html>
<html>
    <head>
        <meta name="go-import" content="{{.SourceUrl}} git {{.TargetUrl}}">
        <meta http-equiv="refresh" content="0; url={{.TargetUrl}}">
  	</head>
  	<body>
    	Redirecting to <a href="{{.TargetUrl}}">{{.TargetUrl}}</a>
  	</body>
</html>
`

func buildProjectUrl(baseUrl, projectDir string) (string, error) {
	base, err := url.Parse(baseUrl)
	if err != nil {
		return "", err
	}

	project, err := url.Parse(projectDir)
	if err != nil {
		return "", err
	}

	return base.ResolveReference(project).String(), nil
}

func process(sourceBaseUrl, targetBaseUrl, projectListPath, buildDir string) error {
	data, err := os.ReadFile(projectListPath)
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

		sourceUrl, err := buildProjectUrl(sourceBaseUrl, project)
		if err != nil {
			return err
		}

		targetUrl, err := buildProjectUrl(targetBaseUrl, project)
		if err != nil {
			return err
		}

		// The go-import prefix must be the bare import path, without a scheme.
		importPrefix := strings.TrimPrefix(strings.TrimPrefix(sourceUrl, "https://"), "http://")

		tmplArgs := map[string]string{
			"SourceUrl": importPrefix,
			"TargetUrl": targetUrl,
		}

		if err := tmpl.Execute(fp, tmplArgs); err != nil {
			return err
		}

		if err := fp.Close(); err != nil {
			return err
		}
	}

	return nil
}

func main() {
	var (
		sourceBaseUrl   = flag.String("source_url", "", "Source URL")
		targetBaseUrl   = flag.String("target_url", "", "Target URL")
		projectListPath = flag.String("list_path", "projects.json", "Project list path")
		buildDir        = flag.String("build_dir", "build", "Build directory")
	)

	flag.Parse()

	if len(*sourceBaseUrl) == 0 || len(*targetBaseUrl) == 0 {
		flag.Usage()
		os.Exit(2)
	}

	if err := process(*sourceBaseUrl, *targetBaseUrl, *projectListPath, *buildDir); err != nil {
		log.Fatal(err)
	}
}
