package resolve

import (
	"bufio"
	"crypto/rand"
	"encoding/binary"
	"net"
	"os"
	"strings"
	"time"
)

type Result struct {
	Canonical string
	Addresses []string
	Resolves  bool
	Dangling  bool
}

const (
	typeA     = 1
	typeNS    = 2
	typeCNAME = 5
	rcodeName = 3
)

func NS(host string) []string {
	servers := nameservers()
	answers, _, ok := resolve(servers, host, typeNS)
	if !ok {
		return nil
	}
	var out []string
	for _, answer := range answers {
		if answer.kind == typeNS && answer.data != "" {
			out = append(out, strings.TrimSuffix(answer.data, "."))
		}
	}
	return out
}

func Resolves(host string) bool {
	servers := nameservers()
	addresses, _, ok := queryA(servers, host)
	if !ok {
		if _, err := net.LookupHost(host); err == nil {
			return true
		}
		return false
	}
	return len(addresses) > 0
}

func Wildcard(parent string) bool {
	probe := randomLabel() + "." + parent
	return Lookup(probe).Resolves
}

func randomLabel() string {
	var id [4]byte
	rand.Read(id[:])
	const alphabet = "abcdefghijklmnopqrstuvwxyz0123456789"
	out := make([]byte, 12)
	for index := range out {
		out[index] = alphabet[int(id[index%len(id)])*(index+7)%len(alphabet)]
	}
	return "wc" + string(out)
}

func Lookup(host string) Result {
	servers := nameservers()
	canonical := ""
	resolves := false
	nxdomain := false

	if cname, ok := queryCNAME(servers, host); ok && cname != "" {
		canonical = strings.TrimSuffix(cname, ".")
	}
	addresses, rcode, ok := queryA(servers, host)
	if ok {
		resolves = len(addresses) > 0
		nxdomain = rcode == rcodeName
	} else {
		return stdlib(host)
	}

	result := Result{Canonical: canonical, Addresses: addresses, Resolves: resolves}
	if canonical != "" && !strings.EqualFold(canonical, host) && (!resolves || nxdomain) {
		result.Dangling = true
	}
	return result
}

func stdlib(host string) Result {
	result := Result{}
	if canonical, err := net.LookupCNAME(host); err == nil {
		result.Canonical = strings.TrimSuffix(canonical, ".")
	}
	addresses, err := net.LookupHost(host)
	if err == nil {
		result.Addresses = addresses
		result.Resolves = len(addresses) > 0
		return result
	}
	if result.Canonical != "" && !strings.EqualFold(result.Canonical, host) {
		result.Dangling = true
	}
	return result
}

var override string

func SetResolver(address string) {
	override = address
}

func nameservers() []string {
	if override != "" {
		return []string{override}
	}
	file, err := os.Open("/etc/resolv.conf")
	if err == nil {
		defer file.Close()
		var out []string
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			fields := strings.Fields(scanner.Text())
			if len(fields) >= 2 && fields[0] == "nameserver" {
				out = append(out, fields[1])
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return []string{"1.1.1.1", "8.8.8.8"}
}

func queryCNAME(servers []string, host string) (string, bool) {
	answers, _, ok := resolve(servers, host, typeCNAME)
	if !ok {
		return "", false
	}
	for _, answer := range answers {
		if answer.kind == typeCNAME {
			return answer.data, true
		}
	}
	return "", true
}

func queryA(servers []string, host string) ([]string, int, bool) {
	answers, rcode, ok := resolve(servers, host, typeA)
	if !ok {
		return nil, 0, false
	}
	var addresses []string
	for _, answer := range answers {
		if answer.kind == typeA {
			addresses = append(addresses, answer.data)
		}
	}
	return addresses, rcode, true
}

type record struct {
	kind uint16
	data string
}

func resolve(servers []string, host string, qtype uint16) ([]record, int, bool) {
	query := buildQuery(host, qtype)
	for _, server := range servers {
		address := server
		if _, _, portErr := net.SplitHostPort(server); portErr != nil {
			address = net.JoinHostPort(server, "53")
		}
		connection, err := net.DialTimeout("udp", address, 3*time.Second)
		if err != nil {
			continue
		}
		connection.SetDeadline(time.Now().Add(3 * time.Second))
		if _, err := connection.Write(query); err != nil {
			connection.Close()
			continue
		}
		buffer := make([]byte, 1232)
		read, err := connection.Read(buffer)
		connection.Close()
		if err != nil {
			continue
		}
		if answers, rcode, ok := parse(buffer[:read]); ok {
			return answers, rcode, true
		}
	}
	return nil, 0, false
}

func buildQuery(host string, qtype uint16) []byte {
	var id [2]byte
	rand.Read(id[:])
	message := []byte{id[0], id[1], 0x01, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	for _, label := range strings.Split(strings.TrimSuffix(host, "."), ".") {
		if label == "" {
			continue
		}
		message = append(message, byte(len(label)))
		message = append(message, []byte(label)...)
	}
	message = append(message, 0x00)
	message = append(message, byte(qtype>>8), byte(qtype))
	message = append(message, 0x00, 0x01)
	return message
}

func parse(message []byte) ([]record, int, bool) {
	if len(message) < 12 {
		return nil, 0, false
	}
	rcode := int(message[3] & 0x0f)
	questions := int(binary.BigEndian.Uint16(message[4:6]))
	answers := int(binary.BigEndian.Uint16(message[6:8]))
	offset := 12
	for index := 0; index < questions; index++ {
		next, ok := skipName(message, offset)
		if !ok || next+4 > len(message) {
			return nil, rcode, false
		}
		offset = next + 4
	}
	var out []record
	for index := 0; index < answers; index++ {
		next, ok := skipName(message, offset)
		if !ok || next+10 > len(message) {
			break
		}
		kind := binary.BigEndian.Uint16(message[next : next+2])
		length := int(binary.BigEndian.Uint16(message[next+8 : next+10]))
		rdata := next + 10
		if rdata+length > len(message) {
			break
		}
		switch kind {
		case typeA:
			if length == 4 {
				out = append(out, record{kind: typeA, data: net.IP(message[rdata : rdata+4]).String()})
			}
		case typeCNAME:
			if name, ok := readName(message, rdata); ok {
				out = append(out, record{kind: typeCNAME, data: name})
			}
		case typeNS:
			if name, ok := readName(message, rdata); ok {
				out = append(out, record{kind: typeNS, data: name})
			}
		}
		offset = rdata + length
	}
	return out, rcode, true
}

func skipName(message []byte, offset int) (int, bool) {
	for offset < len(message) {
		length := int(message[offset])
		if length == 0 {
			return offset + 1, true
		}
		if length&0xc0 == 0xc0 {
			return offset + 2, true
		}
		offset += length + 1
	}
	return 0, false
}

func readName(message []byte, offset int) (string, bool) {
	var labels []string
	jumped := false
	guard := 0
	for offset < len(message) {
		guard++
		if guard > 128 {
			return "", false
		}
		length := int(message[offset])
		if length == 0 {
			break
		}
		if length&0xc0 == 0xc0 {
			if offset+1 >= len(message) {
				return "", false
			}
			pointer := int(binary.BigEndian.Uint16(message[offset:offset+2]) & 0x3fff)
			offset = pointer
			jumped = true
			continue
		}
		if offset+1+length > len(message) {
			return "", false
		}
		labels = append(labels, string(message[offset+1:offset+1+length]))
		offset += length + 1
	}
	_ = jumped
	return strings.Join(labels, "."), true
}
