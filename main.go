package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
)


// ########## Posts ##########

type PostMeta struct {
	Title   string     `json:"title"`
}

type Post struct {
	Meta		PostMeta
	Content template.HTML
	Uri			string
	DirPath    string
}

func parsePostMeta(path string) PostMeta {
	data, err := os.ReadFile(filepath.Join(path, "meta.json"))
	if err != nil {
		panic(err)
	}

	var meta PostMeta
	err = json.Unmarshal(data, &meta)
	if err != nil {
		panic(err)
	}

	return meta
}

func parsePost(dirpath string) Post {
	// Read and parse meta data
	meta := parsePostMeta(dirpath)

	// Read html file
	content, err := os.ReadFile(filepath.Join(dirpath, "index.html"))
	if err != nil {
		panic(err)
	}
	
	uri := path.Join("/posts", filepath.Base(dirpath))

	return Post{
		Meta: meta,
		Content: template.HTML(string(content)),
		Uri: uri,
		DirPath: dirpath,
	}
}

func getPosts(dirpath string) []Post {
	var posts []Post
	err := filepath.WalkDir(dirpath, func (path string, info fs.DirEntry, err error) error {
		if err != nil {
			panic("getPosts")
		}

		if info.IsDir() && dirpath != path {
			if filepath.Dir(path) != dirpath {
				return fs.SkipDir
			}
			post := parsePost(path)
			posts = append(posts, post)
		}
		return err
	})

	if err != nil {
		panic("getPosts")
	}
	return posts
}

// ########## Handlers ##########

func indexHandler(w http.ResponseWriter, r *http.Request) {
	posts := getPosts("posts")
	tmpl := template.Must(template.ParseFiles("./index.html"))
	tmpl.Execute(w, posts)
}

func startServer() *http.Server {
	mux := http.NewServeMux()

	// Routing file-servers
	mux.Handle("/css/", http.StripPrefix("/css", http.FileServer(http.Dir("css/"))))
	mux.Handle("/fonts/", http.StripPrefix("/fonts", http.FileServer(http.Dir("fonts/"))))
	mux.Handle("/images/", http.StripPrefix("/images", http.FileServer(http.Dir("images/"))))

	tmpl := template.Must(template.ParseFiles("./post_template.html"))
	posts := getPosts("posts")
	for _, post := range posts {
		mux.HandleFunc(post.Uri+"/", func(w http.ResponseWriter, r *http.Request) {
			tmpl.Execute(w, post)
		})

		imagesPath := path.Join(post.DirPath, "images")
		imagesUri := path.Join(post.Uri, "images")
		mux.Handle(imagesUri+"/", http.StripPrefix(imagesPath, http.FileServer(http.Dir(imagesPath))))
	}

	// Routing pages
	mux.HandleFunc("/", indexHandler)

	server := &http.Server{Addr: ":8080", Handler: mux}
	go server.ListenAndServe()
	return server
}

func main() {
	fmt.Println("Running on port 8080.")
	fmt.Println("- URL: http://localhost:8080")

	server := startServer()

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		switch line {
		case "update":
			fmt.Println("Restarting...")
			server.Shutdown(context.Background())
			server = startServer()
			fmt.Println("Done.")
		}
	}
}

