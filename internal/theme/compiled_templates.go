package theme

import (
	"embed"
	"io/fs"
	"path"
	"strings"

	"aether/internal/template"
)

type compiledTemplates struct {
	dir   string
	names []string
	files map[string]template.Compiled
	err   error
}

func compileTemplates(fsys embed.FS, dir string) compiledTemplates {
	store := compiledTemplates{dir: dir, files: make(map[string]template.Compiled)}
	store.names, store.err = template.ListTemplates(fsys, dir)
	if store.err != nil {
		return store
	}
	store.err = fs.WalkDir(fsys, dir, func(entry string, info fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		data, err := fs.ReadFile(fsys, entry)
		if err != nil {
			return err
		}
		store.files[strings.TrimPrefix(entry, dir+"/")] = template.Compile(string(data))
		return nil
	})
	return store
}

func (w *Writer) templateNames() ([]string, error) {
	if w.templatesDir == w.compiled.dir {
		return w.compiled.names, w.compiled.err
	}
	return template.ListTemplates(w.templatesFS, w.templatesDir)
}

func (w *Writer) renderTemplate(name string, variables map[string]string) (string, error) {
	if w.templatesDir == w.compiled.dir {
		if source, exists := w.compiled.files[name]; exists {
			return source.Render(variables), nil
		}
	}
	source, err := fs.ReadFile(w.templatesFS, path.Join(w.templatesDir, name))
	if err != nil {
		return "", err
	}
	return template.Compile(string(source)).Render(variables), nil
}
