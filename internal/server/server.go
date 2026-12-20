package server

type VirtualServer struct {
	ID   int
	Name string
	Cap  int
}

func New(id int, name string, cap int) *VirtualServer {
	return &VirtualServer{ID: id, Name: name, Cap: cap}
}
