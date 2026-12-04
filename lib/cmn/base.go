package cmn

import (
	// "calendar-note-gin/assets"
	"crypto/md5"
	crand "crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"math/big"
	"math/rand"
	"os"
	"path"
	"strconv"
	"strings"
	"sun-panel/assets"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	// 时间格式

	TimeFormatMode1         = "2006-01-02 15:04:05" // 标准格式
	TimeFormatMode4         = "2006-01-02 15:04"    // 标准格式 无秒
	TimeFormatMode2         = "Mon Jan 2 15:04:05 -0700 MST 2006"
	TimeFormatMode3         = "Mon, 2 Jan 2006 15:04:05 -0700 MST" // webdav格式
	TimeYYYY_mm_dd          = "2006-01-02"
	TIME_MODE_REMINDER_TIME = "200601021504" // 提醒定时器的执行时间格式

	// 随机码字典

	RAND_CODE_MODE1 = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789" // 大写，小写，数字
	RAND_CODE_MODE2 = "abcdefghijklmnopqrstuvwxyz0123456789"                           // 小写，数字
	RAND_CODE_MODE3 = "0123456789"                                                     // 数字
)

type Version_Info struct {
	Version      string
	Version_code int
}

func GetTime() string {
	return time.Unix(time.Now().Unix(), 0).Format(TimeFormatMode1)
}

// 字符串转时间
func StrToTime(timeMode, formatTimeStr string) (t time.Time, err error) {
	loc, err := time.LoadLocation("Local")
	if err != nil {
		return
	}
	t, err = time.ParseInLocation(timeMode, formatTimeStr, loc) //使用模板在对应时区转化为time.time类型
	return
}

// md5获取
func Md5(str string) string {
	md5Byte := md5.Sum([]byte(str))
	return hex.EncodeToString(md5Byte[:])
}

func RandNum(n int) int {
	rand.Seed(time.Now().Unix())
	return rand.Intn(n)
}

// 随机生成编码（使用 crypto/rand 确保密码学安全随机性）
// 随机码字典内容 参考常量 RAND_CODE_MODE*
func BuildRandCode(count int, secret_content string) (code string) {
	if secret_content == "" {
		secret_content = RAND_CODE_MODE1
	}
	if count <= 0 {
		return ""
	}
	alphabetLen := big.NewInt(int64(len(secret_content)))
	var b strings.Builder
	b.Grow(count)
	for i := 0; i < count; i++ {
		n, err := crand.Int(crand.Reader, alphabetLen)
		if err != nil {
			return BuildRandCodeBySeed(count, secret_content, time.Now().UnixNano())
		}
		b.WriteByte(secret_content[n.Int64()])
	}
	return b.String()
}

// 随机生成编码 参考常量 RAND_CODE_MODE*
func BuildRandCodeBySeed(count int, secret_content string, seed int64) (code string) {
	// 获取纳秒作为随机数种子
	rand.Seed(seed)
	if secret_content == "" {
		secret_content = RAND_CODE_MODE1
	}
	for i := 0; i < count; i++ {
		code += string(secret_content[rand.Intn(len(secret_content))])
	}
	return code
}

func InSlice(items []string, item string) bool {
	for _, eachItem := range items {
		if eachItem == item {
			return true
		}
	}
	return false
}

// 字符串转int
func StrToInt(str string) int {
	intStr, _ := strconv.Atoi(str)
	return intStr
}

// uint 转string
func UintToStr(c uint) string {
	return strconv.FormatUint(uint64(c), 10)
}

// uint 转string
func StrToUint(s string) uint {
	// i, _ := strconv.Atoi(s)
	u, _ := strconv.ParseUint(s, 10, 64)
	return uint(u)
}

// 获取系统信息
func GetSysVersionInfo() Version_Info {
	cBytes, _ := assets.Asset("assets/version")
	c := string(cBytes)
	info := strings.Split(c, "|")

	return Version_Info{
		Version_code: StrToInt(info[0]),
		Version:      info[1],
	}
}

// 文件是否存在
func PathExists(path string) (bool, error) {

	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// 截取字符串，支持多字节字符
// start：起始下标，负数从从尾部开始，最后一个为-1
// length：截取长度，负数表示截取到末尾
func SubRuneStr(str string, start int, length int) (result string) {
	s := []rune(str)
	total := len(s)
	if total == 0 {
		return
	}
	// 允许从尾部开始计算
	if start < 0 {
		start = total + start
		if start < 0 {
			return
		}
	}
	if start > total {
		return
	}
	// 到末尾
	if length < 0 {
		length = total
	}

	end := start + length
	if end > total {
		result = string(s[start:])
	} else {
		result = string(s[start:end])
	}

	return
}

// 字符串长度
func RuneStrLen(str string) int {
	return len([]rune(str))
}

// 是否在数组中
func InStringArray(arr []string, item string) bool {
	for _, v := range arr {
		if v == item {
			return true
		}
	}
	return false
}

// InArray 只读线性遍历判断元素是否存在（绝不原地排序修改调用方底层切片，避免并发数据竞态）
func InArray[T uint | int | int8 | int64 | float32 | float64 | string](arr []T, item T) bool {
	for _, v := range arr {
		if v == item {
			return true
		}
	}
	return false
}

// 从Assets文件夹中抽取文件保存到路径
// AssetsTakeFileToPath("config.ini", targetPath string)
func AssetsTakeFileToPath(assetsPath, targetPath string) error {
	bytes, err := assets.Asset("assets/" + assetsPath)
	if err != nil {
		return err
	}
	targetPathPath := path.Dir(targetPath)
	exists, err := PathExists(targetPathPath)

	if err != nil {
		return err
	}
	if !exists {
		if err := os.MkdirAll(targetPathPath, 0750); err != nil {
			return err
		}
	}
	return os.WriteFile(targetPath, bytes, 0600)
}

// 兼容历史三重 MD5 密码散列（仅用于旧账号登录兼容迁移与单元测试）
func PasswordEncryption(password string) string {
	return Md5(Md5(Md5(password)))
}

// HashPassword 使用加盐 bcrypt 对密码做强散列
func HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// IsBcryptHash 判断存储的密码哈希是否为 bcrypt 格式
func IsBcryptHash(stored string) bool {
	return strings.HasPrefix(stored, "$2a$") || strings.HasPrefix(stored, "$2b$") || strings.HasPrefix(stored, "$2y$")
}

// VerifyPassword 校验明文密码是否匹配数据库哈希；同时兼容存量三重 MD5 并在命中旧哈希时返回 needsUpgrade=true 供无感重哈希升级
func VerifyPassword(storedHash, plain string) (matched bool, needsUpgrade bool) {
	if storedHash == "" {
		return false, false
	}
	if IsBcryptHash(storedHash) {
		return bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(plain)) == nil, false
	}
	legacy := PasswordEncryption(plain)
	if subtle.ConstantTimeCompare([]byte(storedHash), []byte(legacy)) == 1 {
		return true, true
	}
	return false, false
}
