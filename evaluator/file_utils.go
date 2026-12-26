package evaluator

import (
	"fmt"
	"mwnci/object"
	"mwnci/typing"
	"os"
	"strings"
	"syscall"
)

func Fgetc(args ...object.Object) object.Object {
	if err := typing.Check(
		"fgetc", args,
		typing.ExactArgs(1),
		typing.WithTypes(object.INTEGER_OBJ),
	); err != nil {
		return newError("%s", err.Error())
	}

	var (
		fd int
		n  = 1
	)

	fd = int(args[0].(*object.Integer).Value)

	if len(args) == 2 {
		n = int(args[1].(*object.Integer).Value)
	}

	buf := make([]byte, n)
	n, err := syscall.Read(fd, buf)
	if err != nil {
		return newError("IOError: %s", err)
	}
	charbyte := string(buf[:n])
	return &object.String{Value: charbyte}
}

func Fgets(args ...object.Object) object.Object {
	if err := typing.Check(
		"fgets", args,
		typing.RangeOfArgs(1, 2),
		typing.WithTypes(object.INTEGER_OBJ, object.INTEGER_OBJ),
	); err != nil {
		return newError("%s", err.Error())
	}

	var (
		fd int
		n  = DefaultBufferSize
	)

	fd = int(args[0].(*object.Integer).Value)
	if len(args) == 2 {
		n = int(args[1].(*object.Integer).Value)
	}

	fullstring := ""
	buf := make([]byte, n)
	offset, err := syscall.Seek(fd, 0, 1)
	if err != nil {
		return newError("IOError: %s", err)
	}
	n, err = syscall.Read(fd, buf)
	if len(buf[:n]) == 0 {
		return FALSE
	}
	if err != nil {
		return newError("IOError: %s", err)
	}
	index := strings.Index(string(buf), "\n")
	if index == -1 {
		fullstring = string(buf)
	} else {
		fullstring = string(buf[:index])
	}
	offset = offset + int64(len(fullstring)) + 1
	_, err = syscall.Seek(fd, offset, 0)
	if err != nil {
		return newError("IOError: %s", err)
	}
	return &object.String{Value: fullstring}
}

func Ftell(args ...object.Object) object.Object {
	if err := typing.Check(
		"ftell", args,
		typing.ExactArgs(1),
		typing.WithTypes(object.INTEGER_OBJ),
	); err != nil {
		return newError("%s", err.Error())
	}

	var (
		fd int
	)

	fd = int(args[0].(*object.Integer).Value)

	offset, err := syscall.Seek(fd, 0, 1)
	if err != nil {
		return newError("IOError: %s", err)
	}

	return &object.Integer{Value: offset}
}

func parseMode(mode string) (int, error) {
	var flag int
	for _, c := range mode {
		switch c {
		case 'r':
			if (flag & os.O_WRONLY) != 0 {
				flag |= os.O_RDWR
			} else {
				flag |= os.O_RDONLY
			}
		case 'w':
			if (flag & os.O_RDONLY) != 0 {
				flag |= os.O_RDWR
			} else {
				flag |= os.O_WRONLY
			}
		case 'a':
			flag |= os.O_APPEND
		default:
			return 0, fmt.Errorf("ValueError: mode string must be one of 'r', 'w', 'a', not '%c'", c)
		}
	}

	if (flag&os.O_WRONLY) != 0 || (flag&os.O_RDWR) != 0 {
		flag |= os.O_CREATE
		if (flag & os.O_APPEND) == 0 {
			flag |= os.O_TRUNC
		}
	}

	if !((flag == os.O_RDONLY) || (flag&os.O_WRONLY != 0) || (flag&os.O_RDWR != 0)) {
		return 0, fmt.Errorf("ValueError: mode string must be at least one of 'r', 'w', or 'rw'")
	}

	return flag, nil
}

func FOpen(args ...object.Object) object.Object {
	if err := typing.Check(
		"fopen", args,
		typing.RangeOfArgs(1, 2),
		typing.WithTypes(object.STRING_OBJ, object.STRING_OBJ),
	); err != nil {
		return newError("%s", err.Error())
	}

	var (
		filename string
		mode            = "r"
		perm     uint32 = 0640
	)

	filename = args[0].(*object.String).Value

	if len(args) == 2 {
		mode = args[1].(*object.String).Value
	}

	flag, err := parseMode(mode)
	if err != nil {
		return newError("%s", err.Error())
	}

	fd, err := syscall.Open(filename, flag, perm)
	if err != nil {
		return newError("IOError: %s", err)
	}

	return &object.Integer{Value: int64(fd)}
}
