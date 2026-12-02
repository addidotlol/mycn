package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/addidotlol/mycn"
)

const (
	configName = "mycn.json"
	mygoModule = "github.com/egoist/mygo"
)

var coreFiles = []string{"theme.go", "presets.go", "variant.go", "styles.go", "icons.go"}

type config struct {
	Dir string `json:"dir"`
}

type project struct {
	root   string
	module string
	gomod  string
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "init":
		err = runInit(os.Args[2:])
	case "add":
		err = runAdd(os.Args[2:])
	case "list":
		fmt.Println(strings.Join(components(), "\n"))
	case "help", "-h", "--help":
		usage()
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "mycn:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `usage:
  mycn init [-dir mycn] [-overwrite]   write mycn.json and the core theme files
  mycn add [-overwrite] [-all] <component>...
  mycn list                            list available components
`)
}

func runInit(args []string) error {
	flags := flag.NewFlagSet("init", flag.ExitOnError)
	dir := flags.String("dir", "mycn", "directory for components, relative to the module root")
	overwrite := flags.Bool("overwrite", false, "replace existing files")
	flags.Parse(args)

	p, err := findProject()
	if err != nil {
		return err
	}
	cfg := config{Dir: filepath.ToSlash(filepath.Clean(*dir))}
	pkg, err := packageName(cfg)
	if err != nil {
		return err
	}
	data, _ := json.MarshalIndent(cfg, "", "  ")
	if err := os.WriteFile(filepath.Join(p.root, configName), append(data, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Println("wrote", configName)
	if err := install(p, cfg, coreFiles, *overwrite); err != nil {
		return err
	}
	checkMygo(p)
	fmt.Printf("\nimport %q, then call %s.UsePreset(c, &%s.Neutral) at the top of your view\n", p.module+"/"+cfg.Dir, pkg, pkg)
	return nil
}

func runAdd(args []string) error {
	flags := flag.NewFlagSet("add", flag.ExitOnError)
	overwrite := flags.Bool("overwrite", false, "replace existing component files")
	all := flags.Bool("all", false, "add every component")
	flags.Parse(args)

	names := flags.Args()
	if *all {
		names = components()
	}
	if len(names) == 0 {
		return fmt.Errorf("name at least one component (or -all); available: %s", strings.Join(components(), ", "))
	}
	available := components()
	for _, n := range names {
		if !slices.Contains(available, n) {
			return fmt.Errorf("unknown component %q; available: %s", n, strings.Join(available, ", "))
		}
	}

	p, err := findProject()
	if err != nil {
		return err
	}
	cfg, err := loadConfig(p)
	if err != nil {
		return err
	}
	if err := install(p, cfg, coreFiles, false); err != nil {
		return err
	}
	files := make([]string, len(names))
	for i, n := range names {
		files[i] = n + ".go"
	}
	return install(p, cfg, files, *overwrite)
}

func components() []string {
	entries, _ := fs.Glob(mycn.Source, "*.go")
	var names []string
	for _, e := range entries {
		if e == "registry.go" || slices.Contains(coreFiles, e) {
			continue
		}
		names = append(names, strings.TrimSuffix(e, ".go"))
	}
	return names
}

func install(p project, cfg config, files []string, overwrite bool) error {
	pkg, err := packageName(cfg)
	if err != nil {
		return err
	}
	dir := filepath.Join(p.root, filepath.FromSlash(cfg.Dir))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, name := range files {
		target := filepath.Join(dir, name)
		shown := filepath.ToSlash(filepath.Join(cfg.Dir, name))
		_, statErr := os.Stat(target)
		exists := statErr == nil
		if exists && !overwrite {
			if !slices.Contains(coreFiles, name) {
				fmt.Printf("skipped %s (exists, pass -overwrite to replace)\n", shown)
			}
			continue
		}
		src, err := mycn.Source.ReadFile(name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(target, renamePackage(src, pkg), 0o644); err != nil {
			return err
		}
		verb := "created"
		if exists {
			verb = "replaced"
		}
		fmt.Println(verb, shown)
	}
	return nil
}

func renamePackage(src []byte, pkg string) []byte {
	return []byte(strings.Replace(string(src), "package mycn\n", "package "+pkg+"\n", 1))
}

func packageName(cfg config) (string, error) {
	if filepath.IsAbs(cfg.Dir) || strings.HasPrefix(cfg.Dir, "..") {
		return "", fmt.Errorf("dir %q must be inside the module", cfg.Dir)
	}
	name := filepath.Base(filepath.FromSlash(cfg.Dir))
	if !token.IsIdentifier(name) || token.IsKeyword(name) {
		return "", fmt.Errorf("%q can't be a Go package name; choose a -dir whose last element is a valid identifier", name)
	}
	return name, nil
}

func loadConfig(p project) (config, error) {
	data, err := os.ReadFile(filepath.Join(p.root, configName))
	if errors.Is(err, fs.ErrNotExist) {
		return config{}, fmt.Errorf("no %s in %s; run `mycn init` first", configName, p.root)
	}
	if err != nil {
		return config{}, err
	}
	var cfg config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return config{}, fmt.Errorf("%s: %w", configName, err)
	}
	if cfg.Dir == "" {
		return config{}, fmt.Errorf("%s: dir is empty", configName)
	}
	return cfg, nil
}

func findProject() (project, error) {
	dir, err := os.Getwd()
	if err != nil {
		return project{}, err
	}
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil {
			module := modulePath(string(data))
			if module == "" {
				return project{}, fmt.Errorf("no module line in %s", filepath.Join(dir, "go.mod"))
			}
			return project{root: dir, module: module, gomod: string(data)}, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return project{}, errors.New("no go.mod found; run this inside a Go module")
		}
		dir = parent
	}
}

func modulePath(gomod string) string {
	for line := range strings.Lines(gomod) {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module"); ok {
			return strings.Trim(strings.TrimSpace(rest), `"`)
		}
	}
	return ""
}

var mygoRequire = regexp.MustCompile(regexp.QuoteMeta(mygoModule) + `\s+(v\S+)`)

func checkMygo(p project) {
	want := bundledMygoVersion()
	match := mygoRequire.FindStringSubmatch(p.gomod)
	switch {
	case match == nil:
		fmt.Printf("\n%s isn't in go.mod yet: go get %s@%s\n", mygoModule, mygoModule, want)
	case want != "latest" && match[1] != want:
		fmt.Printf("\nnote: these components were written against %s %s and your go.mod has %s\n", mygoModule, want, match[1])
	}
}

func bundledMygoVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "latest"
	}
	for _, dep := range info.Deps {
		if dep.Path == mygoModule {
			return dep.Version
		}
	}
	return "latest"
}
