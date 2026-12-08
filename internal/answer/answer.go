// Package answer met en forme les réponses renvoyées par les solveurs.
//
// Un solveur renvoie any : un int, une string, un Point, plusieurs valeurs...
// Format choisit une représentation lisible et prête à coller sur le site.
package answer

import (
	"fmt"
	"reflect"
	"strings"
)

// Unsolved est affiché à la place d'une réponse nil (partie pas encore codée).
const Unsolved = "—"

// Tuple regroupe plusieurs valeurs en une seule réponse, affichées séparées
// par des virgules. Pratique quand l'énoncé attend par exemple "x,y" :
//
//	return answer.Tuple{x, y}, nil
type Tuple []any

// String implémente fmt.Stringer.
func (t Tuple) String() string {
	parts := make([]string, len(t))
	for i, v := range t {
		parts[i] = Format(v)
	}
	return strings.Join(parts, ",")
}

// Format renvoie la représentation textuelle d'une réponse :
//
//   - nil devient [Unsolved] ;
//   - un fmt.Stringer utilise sa méthode String ;
//   - un slice ou un tableau est joint par des virgules (ex. []int{1, 2} -> "1,2") ;
//   - tout le reste est affiché avec %v.
func Format(v any) string {
	if v == nil {
		return Unsolved
	}
	if s, ok := v.(fmt.Stringer); ok {
		return s.String()
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			return fmt.Sprintf("%s", v)
		}
		items := make(Tuple, rv.Len())
		for i := range rv.Len() {
			items[i] = rv.Index(i).Interface()
		}
		return items.String()
	default:
		return fmt.Sprint(v)
	}
}
