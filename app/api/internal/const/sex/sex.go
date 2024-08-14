package sex

type Sex string

func (s Sex) Int() int {
	switch s {
	case "男":
		return 1
	case "女":
		return 2
	default:
		return 0
	}
}

// SexEnum 获取枚举
func SexEnum(sex int) Sex {
	switch sex {
	case 1:
		return SexBoy
	case 2:
		return SexGirl
	default:
		return ""
	}
}

const (
	SexBoy  Sex = "男"
	SexGirl Sex = "女"
)
