package helper

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"

	"github.com/gogf/gf/v2/errors/gerror"
)

type IDConfuse struct {
	key []byte
}

func NewIDConfuse(key []byte) IDConfuse {
	return IDConfuse{
		key: key,
	}
}

func (ic IDConfuse) Decode(encodeId string) (int64, error) {
	confuseBytes, err := base64.URLEncoding.DecodeString(encodeId)
	if err != nil {
		return 0, gerror.Cause(err)
	}

	if len(confuseBytes)-len(ic.key)-1 < 0 {
		return 0, errors.New("invalid id")
	}

	idBytes := confuseBytes[:len(confuseBytes)-len(ic.key)-1]
	lastBytes := confuseBytes[len(confuseBytes)-1]

	id, err := strconv.ParseInt(string(idBytes), 10, 64)
	if err != nil {
		return 0, gerror.Cause(err)
	}
	if byte(id%256) != lastBytes {
		return 0, errors.New("last key is invalid")
	}

	return id, nil
}

func (ic IDConfuse) Encode(id int64) (string, error) {
	if len(ic.key) == 0 {
		return "", errors.New("key is empty")
	}

	idBytes := []byte(fmt.Sprintf("%d", id))
	confuseBytes := append(idBytes, ic.key...)
	confuseBytes = append(confuseBytes, byte(id%256))

	return base64.URLEncoding.EncodeToString(confuseBytes), nil
}
