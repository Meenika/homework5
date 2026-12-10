package ioflow

import (
	"io"
	"strings"
	"bufio"
	"sort"
    "strconv"
)

// TODO: ReadAllText должен прочитать все данные из io.Reader и вернуть строку.
func ReadAllText(r io.Reader) (string, error) { 
    data, err := io.ReadAll(r)
    if err != nil {
        return "", err
    }
    return string(data), nil
}

// TODO: CountBytes должен посчитать количество байт, доступных через Reader, и вернуть ошибку чтения без потери.
func CountBytes(r io.Reader) (int, error) { 
	count, err := io.Copy(io.Discard, r)
    return int(count), err
}

// TODO: WriteString должен записать text в Writer и вернуть количество записанных байт и ошибку.
func WriteString(w io.Writer, text string) (int, error) { 
	return io.WriteString(w, text)
}

// TODO: WriteLines должен записать каждую строку с переводом строки. При ошибке остановиться и вернуть её.
func WriteLines(w io.Writer, lines []string) error { 
	for _, line := range lines {
        _, err := io.WriteString(w, line+"\n")
        if err != nil {
            return err
        }
    }
    return nil
}

// TODO: CopyAll должен скопировать все данные из src в dst и вернуть число байт.
func CopyAll(dst io.Writer, src io.Reader) (int64, error) { 
	return io.Copy(dst, src)
}

// TODO: CopyUpper должен прочитать src, привести текст к верхнему регистру и записать в dst.
func CopyUpper(dst io.Writer, src io.Reader) (int64, error) { 
	text, err := io.ReadAll(src)
    if err != nil {
        return 0, err
    }
    upper := strings.ToUpper(string(text))
    return io.Copy(dst, strings.NewReader(upper))
}

// TODO: ScanLines должен вернуть все строки из Reader без символов перевода строки.
func ScanLines(r io.Reader) ([]string, error) { 
	scanner := bufio.NewScanner(r)
    lines := []string{}
    for scanner.Scan() {
        lines = append(lines, scanner.Text())
    }
    if err := scanner.Err(); err != nil {
        return nil, err
    }
    return lines, nil
}

// TODO: CountNonEmptyLines должен посчитать строки, которые после TrimSpace не пустые.
func CountNonEmptyLines(r io.Reader) (int, error) { 
	lines, err := ScanLines(r)
    if err != nil {
        return 0, err
    }
    count := 0
    for _, line := range lines {
        if strings.TrimSpace(line) != "" {
            count++
        }
    }
    return count, nil
}

// TODO: FirstLine должен вернуть первую строку. Если строк нет, вернуть пустую строку без ошибки.
func FirstLine(r io.Reader) (string, error) { 
	scanner := bufio.NewScanner(r)
    if scanner.Scan() {
        return scanner.Text(), nil
    }
    if err := scanner.Err(); err != nil {
        return "", err
    }
    return "", nil
}

// TODO: ReadCSVLike должен прочитать строки, разделить каждую по запятой и обрезать пробелы у ячеек.
func ReadCSVLike(r io.Reader) ([][]string, error) { 
	lines, err := ScanLines(r)
    if err != nil {
        return nil, err
    }
    result := [][]string{}
    for _, line := range lines {
        cells := strings.Split(line, ",")
        for i, cell := range cells {
            cells[i] = strings.TrimSpace(cell)
        }
        result = append(result, cells)
    }
    return result, nil
}

// TODO: LimitRead должен прочитать не больше limit байт и вернуть строку. Отрицательный limit считать нулём.
func LimitRead(r io.Reader, limit int) (string, error) { 
	if limit < 0 {
        limit = 0
    }
    reader := io.LimitReader(r, int64(limit))
    text, err := io.ReadAll(reader)
    if err != nil {
        return "", err
    }
    return string(text), nil
}

// TODO: RepeatToWriter должен записать text count раз подряд. count <= 0 ничего не пишет.
func RepeatToWriter(w io.Writer, text string, count int) error { 
	for i := 0; i < count; i++ {
        _, err := io.WriteString(w, text)
        if err != nil {
            return err
        }
    }
    return nil
}

// TODO: BufferReport должен вернуть строки, записанные через Writer в формате "<index>:<line>\n".
func BufferReport(lines []string) string { 
	var builder strings.Builder
    for i, line := range lines {
        builder.WriteString(strconv.Itoa(i))
        builder.WriteString(":")
        builder.WriteString(line)
        builder.WriteString("\n")
    }
    return builder.String()
}

// TODO: ReadAndTrim должен прочитать весь Reader и вернуть строку без пробелов по краям.
func ReadAndTrim(r io.Reader) (string, error) { 
	text, err := ReadAllText(r)
    if err != nil {
        return "", err
    }
    return strings.TrimSpace(text), nil
}

// TODO: WriteKeyValues должен записать пары map в отсортированном по ключу порядке: "key=value\n".
func WriteKeyValues(w io.Writer, values map[string]string) error { 
	keys := make([]string, 0, len(values))
    for key := range values {
        keys = append(keys, key)
    }
    sort.Strings(keys)
    for _, key := range keys {
        _, err := io.WriteString(w, key+"="+values[key]+"\n")
        if err != nil {
            return err
        }
    }
    return nil
}

func Example() string {
	var out strings.Builder
	text, _ := ReadAllText(strings.NewReader("hello"))
	out.WriteString("read: " + text + "\n")
	count, _ := CountNonEmptyLines(strings.NewReader("a\n\n b \n"))
	out.WriteString("non-empty: ")
	out.WriteString(strings.TrimSpace(BufferReport([]string{string(rune('0' + count))})))
	return out.String()
}
