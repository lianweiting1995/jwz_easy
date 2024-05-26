package helper

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"

	"github.com/gogf/gf/v2/errors/gerror"
)

type IDConfuse struct {
}

func NewIDConfuse() IDConfuse {
	return IDConfuse{}
}

func (ic IDConfuse) Decode(id string, key []byte) (int64, error) {
	confuseBytes, err := base64.URLEncoding.DecodeString(id)
	if err != nil {
		return 0, gerror.Cause(err)
	}
	idLength := len(fmt.Sprintf("%d", ^int64(0)))
	if len(confuseBytes) < idLength+len(key) {
		return 0, errors.New("invalid confused string")
	}

	idInt, err := strconv.ParseInt(string(confuseBytes[:idLength]), 10, 64)
	if err != nil {
		return 0, gerror.Cause(err)
	}
	if confuseBytes[len(confuseBytes)-1] != byte(idInt%256) {
		return 0, errors.New("invalid confusion factor")
	}

	return idInt, nil
}

func (ic IDConfuse) Encode(id int64, key []byte) (string, error) {
	if len(key) == 0 {
		return "", errors.New("key is empty")
	}

	idBytes := []byte(fmt.Sprintf("%d", id))
	confuseBytes := append(idBytes, key...)
	confuseBytes = append(confuseBytes, byte(id%256))

	return base64.URLEncoding.EncodeToString(confuseBytes), nil
}
