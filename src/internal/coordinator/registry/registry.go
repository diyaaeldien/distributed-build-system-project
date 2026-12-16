package registry

type WorkerInfo struct {
    ID       string
    Capacity int   
    Epoch    int64
    Alive    bool
}