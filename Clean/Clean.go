package Clean

// ClearWorkSpace parcourt le workspace et supprime tous les éléments
func ClearWorkSpace(space *[][]*string) *[][]*string {
    for i := range *space {
        for j := range (*space)[i] {
            (*space)[i][j] = nil
        }
    }
    return space
}
