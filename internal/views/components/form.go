package components

import (
	g "github.com/maragudk/gomponents"
	h "github.com/maragudk/gomponents/html"
)

// FormRow wraps a label and input in a consistent form row structure
func FormRow(labelText, inputID string, input g.Node) g.Node {
	return h.Div(
		h.Class("form-row"),
		h.Label(h.For(inputID), g.Text(labelText)),
		input,
	)
}

// TextInput creates a text input field with common attributes
func TextInput(name, id, placeholder string, required bool) g.Node {
	attrs := []g.Node{
		h.Type("text"),
		h.Name(name),
		h.ID(id),
	}
	
	if placeholder != "" {
		attrs = append(attrs, h.Placeholder(placeholder))
	}
	
	if required {
		attrs = append(attrs, h.Required())
	}
	
	return h.Input(attrs...)
}

// NumberInput creates a number input field with common attributes
func NumberInput(name, id, value string) g.Node {
	return h.Input(
		h.Type("number"),
		h.Name(name),
		h.ID(id),
		h.Value(value),
	)
}

// Checkbox creates a checkbox input with common attributes
func Checkbox(name, id, value string, checked bool) g.Node {
	attrs := []g.Node{
		h.Type("checkbox"),
		h.Name(name),
		h.ID(id),
		h.Value(value),
	}
	
	if checked {
		attrs = append(attrs, h.Checked())
	}
	
	return h.Input(attrs...)
}
