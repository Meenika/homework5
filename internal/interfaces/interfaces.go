package interfaces

import (
	"fmt"
	"strings"
	"errors"
)

type User struct {
	ID   int
	Name string
}

// TODO: String должен вернуть пользователя в формате "user#<ID>:<Name>".
func (u User) String() string {
	return fmt.Sprintf("user#%d:%s", u.ID, u.Name)
}

// TODO: FormatOne должен вызвать String у переданного значения. Если значение nil, верни пустую строку.
func FormatOne(value fmt.Stringer) string {
	if value == nil {
		return ""
	}
	return value.String()
}

// TODO: FormatMany должен вернуть строки для всех элементов в исходном порядке. nil элементы пропускаются.
func FormatMany(values []fmt.Stringer) []string {
	newStr := make([]string, 0)
	for _, value := range values {
		if value != nil {
			newStr = append(newStr, FormatOne(value))
		}
	}
	return newStr
}

type EmailNotifier struct {
	Address string
}

// TODO: Notify должен вернуть "email:<Address>:<message>".
func (n EmailNotifier) Notify(message string) string {
	return fmt.Sprintf("email:%s:%s", n.Address, message)
}

type PushNotifier struct {
	DeviceID string
}

// TODO: Notify должен вернуть "push:<DeviceID>:<message>".
func (n PushNotifier) Notify(message string) string {
	return fmt.Sprintf("push:%s:%s", n.DeviceID, message)
}

type Notifier interface {
	Notify(message string) string
}

// TODO: SendNotification должен отправить одно сообщение через Notifier. Если Notifier nil, верни пустую строку.
func SendNotification(n Notifier, message string) string {
	if n == nil {
		return ""
	}
	return n.Notify(message)
}

// TODO: SendBatch должен отправить все сообщения и вернуть результаты в том же порядке. nil Notifier даёт пустой результат.
func SendBatch(n Notifier, messages []string) []string {
	newStr := make([]string, 0)
	for _, message := range messages {
		if n != nil {
			newStr = append(newStr, SendNotification(n, message))
		}
		
	}
	return newStr
}

type StaticLoader struct {
	Value string
	Err   error
}

// TODO: Load должен вернуть поля Value и Err без дополнительной обработки.
func (l StaticLoader) Load() (string, error) {
	return l.Value, l.Err
}

type Loader interface {
	Load() (string, error)
}

// TODO: LoadUpper должен загрузить строку, привести её к верхнему регистру и вернуть ошибку без потери, если загрузка не удалась.
func LoadUpper(l Loader) (string, error) {
	if l == nil {
		return "", errors.New("Nil!")
	}
	value, err := l.Load()
	if err != nil {
		return "", err
	}
	value = strings.ToUpper(value)
	return value, nil
}

// TODO: Describe должен вернуть описание динамического типа: nil, string:<value>, user:<String>, notifier:<Notify("ping")>, loader:<loaded>, error:<text> или unknown:<T>.
func Describe(value any) string {
	switch v := value.(type) {
	case nil:
		return "nil"
	case string:
		return "string:" + v
	case User:
		return "user:" + v.String()
	case Notifier:
		return "notifier:" + v.Notify("ping")
	case Loader:
    loaded, err := v.Load()
    	if err != nil {
        	return "loader-error:" + err.Error()
    	}
    return "loader:" + loaded
	case error: 
		return "error:" + v.Error()
	default:
		return fmt.Sprintf("unknown:%T", v)
	return ""
	}
}

// TODO: OnlyErrors должен вернуть тексты только ненулевых ошибок в исходном порядке.
func OnlyErrors(values []error) []string {
	valuesNew := make([]string, 0)
	for _, v := range values {
		if v != nil {
			valuesNew = append(valuesNew, v.Error())
		}
	}
	return valuesNew
}

// TODO: JoinStringers должен отформатировать ненулевые Stringer и объединить их через sep.
func JoinStringers(values []fmt.Stringer, sep string) string {
	joinString := ""
	for i, v := range values {
		if v == nil {
			continue
		}
		if len(values) == i + 1 {
			joinString = joinString + v.String()
		} else {
			joinString = joinString + v.String() + sep
		}
	}
	return joinString
}

// TODO: FirstNonEmptyStringer должен вернуть первую непустую строку среди Stringer. nil и пустые строки пропускаются.
func FirstNonEmptyStringer(values []fmt.Stringer) string {
	nonEmptyString := ""
	for i := 0; i < len(values); i++ {
		if values[i] == nil {
			continue
		}
		if values[i].String() == "" {
			continue
		}
		nonEmptyString = values[i].String()
		break
	}
	return nonEmptyString
}

// TODO: CountStringers должен посчитать, сколько элементов реально реализуют fmt.Stringer.
func CountStringers(values []any) int {
	count := 0
	for i := 0; i < len(values); i++ {
		if _, ok := values[i].(fmt.Stringer); ok {
			count ++
		}
	}
	return count
}

// TODO: NormalizeAndFormat должен обрезать пробелы вокруг String() и схлопнуть пустой результат в "empty".
func NormalizeAndFormat(value fmt.Stringer) string {
	if value == nil {
		return "empty"
	}
	result := strings.TrimSpace(value.String())
	if result == "" {
		return "empty"
	}
	return result
}

func Example() string {
	var out strings.Builder
	fmt.Fprintf(&out, "user: %s\n", FormatOne(User{ID: 7, Name: "Maria"}))
	fmt.Fprintf(&out, "email: %s\n", SendNotification(EmailNotifier{Address: "team@example.com"}, "hello"))
	fmt.Fprintf(&out, "push: %s\n", SendNotification(PushNotifier{DeviceID: "ios-1"}, "hello"))
	fmt.Fprintf(&out, "describe: %s", Describe(User{ID: 8, Name: "Alex"}))
	return out.String()
}
