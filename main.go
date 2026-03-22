package main

import (
	"fmt"
	"io/fs"
	"os"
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
	Content string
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

func parsePost(path string) Post {
	meta := parsePostMeta(path)
	content, err := os.ReadFile(filepath.Join(path, "index.html"))
	if err != nil {
		panic(err)
	}

	return Post{
		Meta: meta,
		Content: string(content),
	}
}

func getPosts(dirpath string) []Post {
	var posts []Post
	err := filepath.WalkDir(dirpath, func (path string, info fs.DirEntry, err error) error {
		fmt.Println(path)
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
	for _, post := range posts {
		fmt.Fprintln(w, post.Meta.Title)
	}
}

func main() {
	posts := getPosts("posts")
	for _, post := range posts {
		fmt.Println(post.Meta.Title)
	}
	http.HandleFunc("/index", indexHandler)

	http.ListenAndServe(":8080", nil)
}
