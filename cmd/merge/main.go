package main
import ("flag"; "fmt"; "os"; "path/filepath")
func main() {
	dry := flag.Bool("n", false, "dry run")
	glob := flag.String("g", "*.svg", "glob pattern")
	flag.Parse()
	files, _ := filepath.Glob(*glob)
	fmt.Println("| file | bytes | mode |\n| --- | --- | --- |")
	for _, f := range files {
		if st, err := os.Stat(f); err == nil { fmt.Printf("| %s | %d | %v |\n", f, st.Size(), *dry) }
	}
}