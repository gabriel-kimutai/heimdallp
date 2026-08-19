package heimdallp

import "testing"

func TestMsgType_String(t *testing.T) {
	tests := []struct {
		msg  MsgType
		want string
	}{
		{M_HELLO, "protocol:hello"},
		{M_HELLO_RESPONSE, "protocol:hello_response"},
		{M_AUTH, "protocol:auth"},
		{M_AUTH_RESPONSE, "protocol:auth_response"},
		{M_ERROR, "protocol:error"},
		{M_PING, "protocol:ping"},
		{M_PONG, "protocol:pong"},
		{M_ACK, "protocol:ack"},

		{M_GET_SYSINFO, "system:get_sysinfo"},
		{M_SYSINFO, "system:sysinfo"},
		{M_GET_CPU_INFO, "system:get_cpu_info"},
		{M_CPU_INFO, "system:cpu_info"},
		{M_GET_MEM_INFO, "system:get_mem_info"},
		{M_MEM_INFO, "system:mem_info"},
		{M_GET_TEMP_INFO, "system:get_temp_info"},
		{M_TEMP_INFO, "system:temp_info"},

		{MsgTypeProcess | 0x0042, "process"},
		{MsgTypeNetwork | 0x0001, "network"},
		{MsgTypeStorage | 0x00FF, "storage"},
		{MsgTypePower | 0x0010, "power"},
		{MsgTypeDisplay | 0x0003, "display"},
		{MsgTypeInput | 0x0007, "input"},
		{MsgTypeMedia | 0x0009, "media"},
		{MsgTypeSecurity | 0x0002, "security"},
		{MsgTypeEvent | 0x0004, "event"},

		{MsgType(0xFF01), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.msg.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMsgType_Category(t *testing.T) {
	tests := []struct {
		msg  MsgType
		want MsgType
	}{
		{M_HELLO, MsgTypeProtocol},
		{M_MEM_INFO, MsgTypeSystem},
		{MsgTypeProcess | 0x0042, MsgTypeProcess},
		{MsgTypeMedia | 0x0009, MsgTypeMedia},
		{MsgType(0xFF01), MsgType(0xFF00)},
	}

	for _, tt := range tests {
		name := tt.msg.String()
		t.Run(name, func(t *testing.T) {
			if got := tt.msg.Category(); got != tt.want {
				t.Errorf("Category() = %#x, want %#x", got, tt.want)
			}
		})
	}
}

func TestMsgTypeValues(t *testing.T) {
	tests := []struct {
		name string
		got  MsgType
		want MsgType
	}{
		{"M_HELLO", M_HELLO, 0x0001},
		{"M_GET_SYSINFO", M_GET_SYSINFO, 0x0100},
		{"M_SYSINFO", M_SYSINFO, 0x0101},
		{"M_GET_MEM_INFO", M_GET_MEM_INFO, 0x0104},
		{"M_MEM_INFO", M_MEM_INFO, 0x0105},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("%s = %#x, want %#x", tt.name, tt.got, tt.want)
			}
		})
	}
}
