package shared

type TaskSpec struct {
    ID      string   `json:"id"`
    Command string   `json:"command"`
    Args    []string `json:"args"`
    Inputs  []string `json:"inputs"`
    Outputs []string `json:"outputs"`
}