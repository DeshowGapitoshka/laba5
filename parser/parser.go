package parser

import (
	"bytes"
	"fmt"
	"strings"
)

func Parser(lines []byte) ([]byte, [][]byte, error) {
	// lines, err := toUTF8(lines)
	// if err != nil {
	// 	log.Fatal(err)
	// }

	line := bytes.TrimPrefix(lines, []byte{255, 254})
	data := bytes.Split(line, []byte("\n"))
	lineNumber := 0
	var signatures []byte
	var datas [][]byte
	var oneSignatures, oneData bool
	for i := 0; i < len(data); i++ {
		var line []byte
		lineNumber++
		row := bytes.TrimSuffix(data[i], []byte("\r"))
		flagData := false
		if len(row) == 0 {
			continue
		}
		if !oneSignatures {
			temp := strings.Fields(string(row))
			if string(temp[0]) == "SIGNATURES" {
				oneSignatures = true
				continue
			}
		}
		if !oneSignatures {
			return nil, nil, fmt.Errorf("ERROR %d bad_header", lineNumber)
		}
		if string(row) == "DATA" && !oneData {
			oneData = true
			continue
		}
		if !oneData {
			s := make([]byte, len(row))
			copy(s, row)
			datas = append(datas, s)
		}
		if oneData {
			for i := 0; i < len(row); i++ {
				signatures = append(signatures, row[i])
			}
			continue
		}
		if flagData {
			datas = append(datas, line)
		}

	}
	if !oneData {
		return nil, nil, fmt.Errorf("ERROR %d bad_header", lineNumber)
	}
	return signatures, datas, nil
}

func ParserForPovih(lines []byte) ([]byte, []byte) {
	datas := bytes.Fields(lines)
	signature := datas[1]
	data := datas[3]
	return signature, data
}

// func toUTF8(raw []byte) ([]byte, error) {
// 	decoder := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewDecoder()
// 	out, _, err := transform.Bytes(decoder, raw)
// 	return out, err
// }
