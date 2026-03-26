package main

import (
	"fmt"
	"io/fs"
	"os"
	"html/template"
	"path"
	"path/filepath"
	"net/http"
	"encoding/json"
)


// ########## Posts ##########

type PostMeta struct {
	Title   string     `json:string`
}

type Post struct {
	Meta		PostMeta
	Content template.HTML
	Uri			string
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
	}
}

func getPosts(dirpath string) []Post {
	var posts []Post
	err := filepath.WalkDir(dirpath, func (path string, info fs.DirEntry, err error) error {
		if err != nil {
			panic("getPosts")
		}

		if info.IsDir() && dirpath != path {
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

func main() {
	mux := http.NewServeMux()

	// Routing a file server

	mux.Handle("/css/", http.StripPrefix("/css", http.FileServer(http.Dir("css/"))))
	mux.Handle("/fonts/", http.StripPrefix("/fonts", http.FileServer(http.Dir("fonts/"))))
	mux.Handle("/images/", http.StripPrefix("/images", http.FileServer(http.Dir("images/"))))

	tmpl := template.Must(template.ParseFiles("./post_template.html"))
	posts := getPosts("posts")
	for _, post := range posts {
		mux.HandleFunc(post.Uri, func(w http.ResponseWriter, r *http.Request) {
			tmpl.Execute(w, post)
		})
	}

	// Routing pages
	mux.HandleFunc("/", indexHandler)

	fmt.Println("Running on port 8080.")
	fmt.Println("http://localhost:8080")

	http.ListenAndServe(":8080", mux)
}

