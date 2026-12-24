package flowfile

// Walk runs fn on els and the elements they hold.
func Walk(els []Element, fn func(Element)) {
	for _, el := range els {
		fn(el)
		Walk(el.Children, fn)
	}
}
