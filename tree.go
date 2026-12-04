package tblx

// Tree is a renderer-neutral forest with optional title and note lines.
// Roots and their descendants are rendered in slice order and must be acyclic.
type Tree struct {
	Title string
	Roots []TreeNode
	Note  string
}

// TreeNode is a labeled item with optional children and muted styling for references.
type TreeNode struct {
	Label    string
	Muted    bool
	Children []TreeNode
}
