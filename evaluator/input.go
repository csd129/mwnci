package evaluator

import (
	"mwnci/object"
	"mwnci/typing"
	"github.com/ergochat/readline"
)

func Input(args ...object.Object) object.Object {
	if err := typing.Check(
		"input", args,
		typing.RangeOfArgs(0, 1),
		typing.WithTypes(object.STRING_OBJ),
	); err != nil {
		return newError("%s", err.Error())
	}
	prompt := "> "
	if len(args) == 1 {
		prompt = args[0].(*object.String).Value
	}
	rl, err := readline.New(prompt)
	if err != nil {
		return newError("%s", err.Error())
	}
	entered, err := rl.ReadLine()
	if err != nil {
		return newError("%s", err.Error())
	}
	

	return &object.String{Value: string(entered)}
}
