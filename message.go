package heimdallp

const (
	FL_REQUEST    = 0x01
	FL_RESPONSE   = 0x02
	FL_EVENT      = 0x04
	FL_ERROR      = 0x08
	FL_COMPRESSED = 0x10
	FL_ENCRYPTED  = 0x20
	FL_RESERVED01 = 0x40
	FL_RESERVED02 = 0x80
)

type MsgType uint16

const (
	MsgTypeProtocol MsgType = 0x0000
	MsgTypeSystem   MsgType = 0x0100
	MsgTypeProcess  MsgType = 0x0200
	MsgTypeNetwork  MsgType = 0x0300
	MsgTypeStorage  MsgType = 0x0400
	MsgTypePower    MsgType = 0x0500
	MsgTypeDisplay  MsgType = 0x0600
	MsgTypeInput    MsgType = 0x0700
	MsgTypeMedia    MsgType = 0x0800
	MsgTypeSecurity MsgType = 0x0900
	MsgTypeEvent    MsgType = 0x0A00
)

// Protocol messages
const (
	M_HELLO          MsgType = MsgTypeProtocol | 0x0001
	M_HELLO_RESPONSE MsgType = MsgTypeProtocol | 0x0002
	M_AUTH           MsgType = MsgTypeProtocol | 0x0003
	M_AUTH_RESPONSE  MsgType = MsgTypeProtocol | 0x0004
	M_ERROR          MsgType = MsgTypeProtocol | 0x0005
	M_PING           MsgType = MsgTypeProtocol | 0x0006
	M_PONG           MsgType = MsgTypeProtocol | 0x0007
	M_ACK            MsgType = MsgTypeProtocol | 0x0008
)

// System messages
const (
	M_GET_SYSINFO MsgType = MsgTypeSystem | 0x0000
	M_SYSINFO     MsgType = MsgTypeSystem | 0x0001

	M_GET_CPU_INFO MsgType = MsgTypeSystem | 0x0002
	M_CPU_INFO     MsgType = MsgTypeSystem | 0x0003

	M_GET_MEM_INFO MsgType = MsgTypeSystem | 0x0004
	M_MEM_INFO     MsgType = MsgTypeSystem | 0x0005

	M_GET_TEMP_INFO MsgType = MsgTypeSystem | 0x0006
	M_TEMP_INFO     MsgType = MsgTypeSystem | 0x0007
)

var (
	msgTypeNames = map[MsgType]string{
		M_HELLO:          "protocol:hello",
		M_HELLO_RESPONSE: "protocol:hello_response",
		M_AUTH:           "protocol:auth",
		M_AUTH_RESPONSE:  "protocol:auth_response",
		M_ERROR:          "protocol:error",
		M_PING:           "protocol:ping",
		M_PONG:           "protocol:pong",
		M_ACK:            "protocol:ack",

		M_GET_SYSINFO:   "system:get_sysinfo",
		M_SYSINFO:       "system:sysinfo",
		M_GET_CPU_INFO:  "system:get_cpu_info",
		M_CPU_INFO:      "system:cpu_info",
		M_GET_MEM_INFO:  "system:get_mem_info",
		M_MEM_INFO:      "system:mem_info",
		M_GET_TEMP_INFO: "system:get_temp_info",
		M_TEMP_INFO:     "system:temp_info",
	}

	categoryNames = map[byte]string{
		byte(MsgTypeProtocol >> 8): "protocol",
		byte(MsgTypeSystem >> 8):   "system",
		byte(MsgTypeProcess >> 8):  "process",
		byte(MsgTypeNetwork >> 8):  "network",
		byte(MsgTypeStorage >> 8):  "storage",
		byte(MsgTypePower >> 8):    "power",
		byte(MsgTypeDisplay >> 8):  "display",
		byte(MsgTypeInput >> 8):    "input",
		byte(MsgTypeMedia >> 8):    "media",
		byte(MsgTypeSecurity >> 8): "security",
		byte(MsgTypeEvent >> 8):    "event",
	}
)

// get high byte category
func (m MsgType) Category() MsgType {
	return MsgType(m & 0xFF00)
}

func (m MsgType) String() string {
	if name, ok := msgTypeNames[m]; ok {
		return name
	}
	if cat, ok := categoryNames[byte(m>>8)]; ok {
		return cat
	}
	return "unknown"
}
