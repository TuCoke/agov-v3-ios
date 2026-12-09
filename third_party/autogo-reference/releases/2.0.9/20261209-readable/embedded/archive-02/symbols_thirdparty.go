package main

import (
	"github.com/eclipse/paho.mqtt.golang"
	"github.com/eclipse/paho.mqtt.golang/packets"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/liyue201/goqr"
	"github.com/tidwall/gjson"
	"go/constant"
	"go/token"
	"reflect"
	"time"
)

func getGinSymbols() map[string]map[string]reflect.Value {
	return map[string]map[string]reflect.Value{
		"github.com/gin-gonic/gin/gin": {
			// 函数
			"BasicAuth":                              reflect.ValueOf(gin.BasicAuth),
			"BasicAuthForProxy":                      reflect.ValueOf(gin.BasicAuthForProxy),
			"BasicAuthForRealm":                      reflect.ValueOf(gin.BasicAuthForRealm),
			"Bind":                                   reflect.ValueOf(gin.Bind),
			"CreateTestContext":                      reflect.ValueOf(gin.CreateTestContext),
			"CreateTestContextOnly":                  reflect.ValueOf(gin.CreateTestContextOnly),
			"CustomRecovery":                         reflect.ValueOf(gin.CustomRecovery),
			"CustomRecoveryWithWriter":               reflect.ValueOf(gin.CustomRecoveryWithWriter),
			"Default":                                reflect.ValueOf(gin.Default),
			"Dir":                                    reflect.ValueOf(gin.Dir),
			"DisableBindValidation":                  reflect.ValueOf(gin.DisableBindValidation),
			"DisableConsoleColor":                    reflect.ValueOf(gin.DisableConsoleColor),
			"EnableJsonDecoderDisallowUnknownFields": reflect.ValueOf(gin.EnableJsonDecoderDisallowUnknownFields),
			"EnableJsonDecoderUseNumber":             reflect.ValueOf(gin.EnableJsonDecoderUseNumber),
			"ErrorLogger":                            reflect.ValueOf(gin.ErrorLogger),
			"ErrorLoggerT":                           reflect.ValueOf(gin.ErrorLoggerT),
			"ForceConsoleColor":                      reflect.ValueOf(gin.ForceConsoleColor),
			"IsDebugging":                            reflect.ValueOf(gin.IsDebugging),
			"Logger":                                 reflect.ValueOf(gin.Logger),
			"LoggerWithConfig":                       reflect.ValueOf(gin.LoggerWithConfig),
			"LoggerWithFormatter":                    reflect.ValueOf(gin.LoggerWithFormatter),
			"LoggerWithWriter":                       reflect.ValueOf(gin.LoggerWithWriter),
			"Mode":                                   reflect.ValueOf(gin.Mode),
			"New":                                    reflect.ValueOf(gin.New),
			"Recovery":                               reflect.ValueOf(gin.Recovery),
			"RecoveryWithWriter":                     reflect.ValueOf(gin.RecoveryWithWriter),
			"SetMode":                                reflect.ValueOf(gin.SetMode),
			"WrapF":                                  reflect.ValueOf(gin.WrapF),
			"WrapH":                                  reflect.ValueOf(gin.WrapH),

			// 常量
			"AuthProxyUserKey":        reflect.ValueOf(constant.MakeFromLiteral("\"proxy_user\"", token.STRING, 0)),
			"AuthUserKey":             reflect.ValueOf(constant.MakeFromLiteral("\"user\"", token.STRING, 0)),
			"BindKey":                 reflect.ValueOf(constant.MakeFromLiteral("\"_gin-gonic/gin/bindkey\"", token.STRING, 0)),
			"BodyBytesKey":            reflect.ValueOf(constant.MakeFromLiteral("\"_gin-gonic/gin/bodybyteskey\"", token.STRING, 0)),
			"ContextKey":              reflect.ValueOf(constant.MakeFromLiteral("\"_gin-gonic/gin/contextkey\"", token.STRING, 0)),
			"ContextRequestKey":       reflect.ValueOf(gin.ContextRequestKey),
			"DebugMode":               reflect.ValueOf(constant.MakeFromLiteral("\"debug\"", token.STRING, 0)),
			"EnvGinMode":              reflect.ValueOf(constant.MakeFromLiteral("\"GIN_MODE\"", token.STRING, 0)),
			"ErrorTypeAny":            reflect.ValueOf(gin.ErrorTypeAny),
			"ErrorTypeBind":           reflect.ValueOf(gin.ErrorTypeBind),
			"ErrorTypeNu":             reflect.ValueOf(constant.MakeFromLiteral("2", token.INT, 0)),
			"ErrorTypePrivate":        reflect.ValueOf(gin.ErrorTypePrivate),
			"ErrorTypePublic":         reflect.ValueOf(gin.ErrorTypePublic),
			"ErrorTypeRender":         reflect.ValueOf(gin.ErrorTypeRender),
			"MIMEHTML":                reflect.ValueOf(constant.MakeFromLiteral("\"text/html\"", token.STRING, 0)),
			"MIMEJSON":                reflect.ValueOf(constant.MakeFromLiteral("\"application/json\"", token.STRING, 0)),
			"MIMEMultipartPOSTForm":   reflect.ValueOf(constant.MakeFromLiteral("\"multipart/form-data\"", token.STRING, 0)),
			"MIMEPOSTForm":            reflect.ValueOf(constant.MakeFromLiteral("\"application/x-www-form-urlencoded\"", token.STRING, 0)),
			"MIMEPlain":               reflect.ValueOf(constant.MakeFromLiteral("\"text/plain\"", token.STRING, 0)),
			"MIMETOML":                reflect.ValueOf(constant.MakeFromLiteral("\"application/toml\"", token.STRING, 0)),
			"MIMEXML":                 reflect.ValueOf(constant.MakeFromLiteral("\"application/xml\"", token.STRING, 0)),
			"MIMEXML2":                reflect.ValueOf(constant.MakeFromLiteral("\"text/xml\"", token.STRING, 0)),
			"MIMEYAML":                reflect.ValueOf(constant.MakeFromLiteral("\"application/x-yaml\"", token.STRING, 0)),
			"MIMEYAML2":               reflect.ValueOf(constant.MakeFromLiteral("\"application/yaml\"", token.STRING, 0)),
			"PlatformCloudflare":      reflect.ValueOf(constant.MakeFromLiteral("\"CF-Connecting-IP\"", token.STRING, 0)),
			"PlatformFlyIO":           reflect.ValueOf(constant.MakeFromLiteral("\"Fly-Client-IP\"", token.STRING, 0)),
			"PlatformGoogleAppEngine": reflect.ValueOf(constant.MakeFromLiteral("\"X-Appengine-Remote-Addr\"", token.STRING, 0)),
			"ReleaseMode":             reflect.ValueOf(constant.MakeFromLiteral("\"release\"", token.STRING, 0)),
			"TestMode":                reflect.ValueOf(constant.MakeFromLiteral("\"test\"", token.STRING, 0)),
			"Version":                 reflect.ValueOf(constant.MakeFromLiteral("\"v1.11.0\"", token.STRING, 0)),

			// 变量
			"DebugPrintFunc":      reflect.ValueOf(&gin.DebugPrintFunc).Elem(),
			"DebugPrintRouteFunc": reflect.ValueOf(&gin.DebugPrintRouteFunc).Elem(),
			"DefaultErrorWriter":  reflect.ValueOf(&gin.DefaultErrorWriter).Elem(),
			"DefaultWriter":       reflect.ValueOf(&gin.DefaultWriter).Elem(),

			// 类型
			"Accounts":           reflect.ValueOf((*gin.Accounts)(nil)),
			"Context":            reflect.ValueOf((*gin.Context)(nil)),
			"ContextKeyType":     reflect.ValueOf((*gin.ContextKeyType)(nil)),
			"Engine":             reflect.ValueOf((*gin.Engine)(nil)),
			"Error":              reflect.ValueOf((*gin.Error)(nil)),
			"ErrorType":          reflect.ValueOf((*gin.ErrorType)(nil)),
			"H":                  reflect.ValueOf((*gin.H)(nil)),
			"HandlerFunc":        reflect.ValueOf((*gin.HandlerFunc)(nil)),
			"HandlersChain":      reflect.ValueOf((*gin.HandlersChain)(nil)),
			"IRouter":            reflect.ValueOf((*gin.IRouter)(nil)),
			"IRoutes":            reflect.ValueOf((*gin.IRoutes)(nil)),
			"LogFormatter":       reflect.ValueOf((*gin.LogFormatter)(nil)),
			"LogFormatterParams": reflect.ValueOf((*gin.LogFormatterParams)(nil)),
			"LoggerConfig":       reflect.ValueOf((*gin.LoggerConfig)(nil)),
			"Negotiate":          reflect.ValueOf((*gin.Negotiate)(nil)),
			"OnlyFilesFS":        reflect.ValueOf((*gin.OnlyFilesFS)(nil)),
			"OptionFunc":         reflect.ValueOf((*gin.OptionFunc)(nil)),
			"Param":              reflect.ValueOf((*gin.Param)(nil)),
			"Params":             reflect.ValueOf((*gin.Params)(nil)),
			"RecoveryFunc":       reflect.ValueOf((*gin.RecoveryFunc)(nil)),
			"ResponseWriter":     reflect.ValueOf((*gin.ResponseWriter)(nil)),
			"RouteInfo":          reflect.ValueOf((*gin.RouteInfo)(nil)),
			"RouterGroup":        reflect.ValueOf((*gin.RouterGroup)(nil)),
			"RoutesInfo":         reflect.ValueOf((*gin.RoutesInfo)(nil)),
			"Skipper":            reflect.ValueOf((*gin.Skipper)(nil)),
		},
	}
}

// ========================================
// gorilla/websocket 第三方包符号
// ========================================
func getWebsocketSymbols() map[string]map[string]reflect.Value {
	return map[string]map[string]reflect.Value{
		"github.com/gorilla/websocket/websocket": {
			// 常量
			"BinaryMessage":                reflect.ValueOf(constant.MakeFromLiteral("2", token.INT, 0)),
			"CloseAbnormalClosure":         reflect.ValueOf(constant.MakeFromLiteral("1006", token.INT, 0)),
			"CloseGoingAway":               reflect.ValueOf(constant.MakeFromLiteral("1001", token.INT, 0)),
			"CloseInternalServerErr":       reflect.ValueOf(constant.MakeFromLiteral("1011", token.INT, 0)),
			"CloseInvalidFramePayloadData": reflect.ValueOf(constant.MakeFromLiteral("1007", token.INT, 0)),
			"CloseMandatoryExtension":      reflect.ValueOf(constant.MakeFromLiteral("1010", token.INT, 0)),
			"CloseMessage":                 reflect.ValueOf(constant.MakeFromLiteral("8", token.INT, 0)),
			"CloseMessageTooBig":           reflect.ValueOf(constant.MakeFromLiteral("1009", token.INT, 0)),
			"CloseNoStatusReceived":        reflect.ValueOf(constant.MakeFromLiteral("1005", token.INT, 0)),
			"CloseNormalClosure":           reflect.ValueOf(constant.MakeFromLiteral("1000", token.INT, 0)),
			"ClosePolicyViolation":         reflect.ValueOf(constant.MakeFromLiteral("1008", token.INT, 0)),
			"CloseProtocolError":           reflect.ValueOf(constant.MakeFromLiteral("1002", token.INT, 0)),
			"CloseServiceRestart":          reflect.ValueOf(constant.MakeFromLiteral("1012", token.INT, 0)),
			"CloseTLSHandshake":            reflect.ValueOf(constant.MakeFromLiteral("1015", token.INT, 0)),
			"CloseTryAgainLater":           reflect.ValueOf(constant.MakeFromLiteral("1013", token.INT, 0)),
			"CloseUnsupportedData":         reflect.ValueOf(constant.MakeFromLiteral("1003", token.INT, 0)),
			"PingMessage":                  reflect.ValueOf(constant.MakeFromLiteral("9", token.INT, 0)),
			"PongMessage":                  reflect.ValueOf(constant.MakeFromLiteral("10", token.INT, 0)),
			"TextMessage":                  reflect.ValueOf(constant.MakeFromLiteral("1", token.INT, 0)),

			// 函数
			"FormatCloseMessage":     reflect.ValueOf(websocket.FormatCloseMessage),
			"IsCloseError":           reflect.ValueOf(websocket.IsCloseError),
			"IsUnexpectedCloseError": reflect.ValueOf(websocket.IsUnexpectedCloseError),
			"IsWebSocketUpgrade":     reflect.ValueOf(websocket.IsWebSocketUpgrade),
			"JoinMessages":           reflect.ValueOf(websocket.JoinMessages),
			"NewClient":              reflect.ValueOf(websocket.NewClient),
			"NewPreparedMessage":     reflect.ValueOf(websocket.NewPreparedMessage),
			"ReadJSON":               reflect.ValueOf(websocket.ReadJSON),
			"Subprotocols":           reflect.ValueOf(websocket.Subprotocols),
			"Upgrade":                reflect.ValueOf(websocket.Upgrade),
			"WriteJSON":              reflect.ValueOf(websocket.WriteJSON),

			// 变量
			"DefaultDialer":   reflect.ValueOf(&websocket.DefaultDialer).Elem(),
			"ErrBadHandshake": reflect.ValueOf(&websocket.ErrBadHandshake).Elem(),
			"ErrCloseSent":    reflect.ValueOf(&websocket.ErrCloseSent).Elem(),
			"ErrReadLimit":    reflect.ValueOf(&websocket.ErrReadLimit).Elem(),

			// 类型
			"BufferPool":      reflect.ValueOf((*websocket.BufferPool)(nil)),
			"CloseError":      reflect.ValueOf((*websocket.CloseError)(nil)),
			"Conn":            reflect.ValueOf((*websocket.Conn)(nil)),
			"Dialer":          reflect.ValueOf((*websocket.Dialer)(nil)),
			"HandshakeError":  reflect.ValueOf((*websocket.HandshakeError)(nil)),
			"PreparedMessage": reflect.ValueOf((*websocket.PreparedMessage)(nil)),
			"Upgrader":        reflect.ValueOf((*websocket.Upgrader)(nil)),

			// 接口 wrapper
			"_BufferPool": reflect.ValueOf((*_github_com_gorilla_websocket_BufferPool)(nil)),
		},
	}
}

type _github_com_gorilla_websocket_BufferPool struct {
	IValue interface{}
	WGet   func() interface{}
	WPut   func(a0 interface{})
}

func (W _github_com_gorilla_websocket_BufferPool) Get() interface{} {
	return W.WGet()
}
func (W _github_com_gorilla_websocket_BufferPool) Put(a0 interface{}) {
	W.WPut(a0)
}

// ========================================
// tidwall/gjson 第三方包符号
// ========================================
func getGjsonSymbols() map[string]map[string]reflect.Value {
	return map[string]map[string]reflect.Value{
		"github.com/tidwall/gjson/gjson": {
			// 函数、常量和变量
			"AddModifier":       reflect.ValueOf(gjson.AddModifier),
			"AppendJSONString":  reflect.ValueOf(gjson.AppendJSONString),
			"DisableEscapeHTML": reflect.ValueOf(&gjson.DisableEscapeHTML).Elem(),
			"DisableModifiers":  reflect.ValueOf(&gjson.DisableModifiers).Elem(),
			"Escape":            reflect.ValueOf(gjson.Escape),
			"False":             reflect.ValueOf(gjson.False),
			"ForEachLine":       reflect.ValueOf(gjson.ForEachLine),
			"Get":               reflect.ValueOf(gjson.Get),
			"GetBytes":          reflect.ValueOf(gjson.GetBytes),
			"GetMany":           reflect.ValueOf(gjson.GetMany),
			"GetManyBytes":      reflect.ValueOf(gjson.GetManyBytes),
			"JSON":              reflect.ValueOf(gjson.JSON),
			"ModifierExists":    reflect.ValueOf(gjson.ModifierExists),
			"Null":              reflect.ValueOf(gjson.Null),
			"Number":            reflect.ValueOf(gjson.Number),
			"Parse":             reflect.ValueOf(gjson.Parse),
			"ParseBytes":        reflect.ValueOf(gjson.ParseBytes),
			"String":            reflect.ValueOf(gjson.String),
			"True":              reflect.ValueOf(gjson.True),
			"Valid":             reflect.ValueOf(gjson.Valid),
			"ValidBytes":        reflect.ValueOf(gjson.ValidBytes),

			// 类型
			"Result": reflect.ValueOf((*gjson.Result)(nil)),
			"Type":   reflect.ValueOf((*gjson.Type)(nil)),
		},
	}
}

// ========================================
// liyue201/goqr 第三方包符号
// ========================================
func getGoqrSymbols() map[string]map[string]reflect.Value {
	return map[string]map[string]reflect.Value{
		"github.com/liyue201/goqr/goqr": {
			// 函数
			"NewRecognizer": reflect.ValueOf(goqr.NewRecognizer),
			"Recognize":     reflect.ValueOf(goqr.Recognize),

			// 变量
			"ErrDataEcc":         reflect.ValueOf(&goqr.ErrDataEcc).Elem(),
			"ErrDataOverflow":    reflect.ValueOf(&goqr.ErrDataOverflow).Elem(),
			"ErrDataUnderflow":   reflect.ValueOf(&goqr.ErrDataUnderflow).Elem(),
			"ErrFormatEcc":       reflect.ValueOf(&goqr.ErrFormatEcc).Elem(),
			"ErrInvalidGridSize": reflect.ValueOf(&goqr.ErrInvalidGridSize).Elem(),
			"ErrInvalidVersion":  reflect.ValueOf(&goqr.ErrInvalidVersion).Elem(),
			"ErrNoQRCode":        reflect.ValueOf(&goqr.ErrNoQRCode).Elem(),
			"ErrOutOfRange":      reflect.ValueOf(&goqr.ErrOutOfRange).Elem(),
			"ErrUnknownDataType": reflect.ValueOf(&goqr.ErrUnknownDataType).Elem(),

			// 类型
			"QRData":     reflect.ValueOf((*goqr.QRData)(nil)),
			"Recognizer": reflect.ValueOf((*goqr.Recognizer)(nil)),

			// 接口 wrapper
			"_Recognizer": reflect.ValueOf((*_github_com_liyue201_goqr_Recognizer)(nil)),
		},
	}
}

type _github_com_liyue201_goqr_Recognizer struct {
	IValue    interface{}
	WBegin    func()
	WCount    func() int
	WDecode   func(index int) (*goqr.QRData, error)
	WEnd      func()
	WSetPixel func(x, y int, val uint8)
}

func (W _github_com_liyue201_goqr_Recognizer) Begin() {
	W.WBegin()
}
func (W _github_com_liyue201_goqr_Recognizer) Count() int {
	return W.WCount()
}
func (W _github_com_liyue201_goqr_Recognizer) Decode(index int) (*goqr.QRData, error) {
	return W.WDecode(index)
}
func (W _github_com_liyue201_goqr_Recognizer) End() {
	W.WEnd()
}
func (W _github_com_liyue201_goqr_Recognizer) SetPixel(x, y int, val uint8) {
	W.WSetPixel(x, y, val)
}

// ========================================
// eclipse/paho.mqtt.golang 第三方包符号
// ========================================
func getPahoMQTTSymbols() map[string]map[string]reflect.Value {
	return map[string]map[string]reflect.Value{
		"github.com/eclipse/paho.mqtt.golang/mqtt": {
			// 函数、常量和变量
			"CLI":                                    reflect.ValueOf(mqtt.CLI),
			"CRITICAL":                               reflect.ValueOf(&mqtt.CRITICAL).Elem(),
			"ConnectMQTT":                            reflect.ValueOf(mqtt.ConnectMQTT),
			"ConnectionNotificationTypeBroker":       reflect.ValueOf(mqtt.ConnectionNotificationTypeBroker),
			"ConnectionNotificationTypeBrokerFailed": reflect.ValueOf(mqtt.ConnectionNotificationTypeBrokerFailed),
			"ConnectionNotificationTypeConnected":    reflect.ValueOf(mqtt.ConnectionNotificationTypeConnected),
			"ConnectionNotificationTypeConnecting":   reflect.ValueOf(mqtt.ConnectionNotificationTypeConnecting),
			"ConnectionNotificationTypeFailed":       reflect.ValueOf(mqtt.ConnectionNotificationTypeFailed),
			"ConnectionNotificationTypeLost":         reflect.ValueOf(mqtt.ConnectionNotificationTypeLost),
			"DEBUG":                                  reflect.ValueOf(&mqtt.DEBUG).Elem(),
			"DEC":                                    reflect.ValueOf(mqtt.DEC),
			"DefaultConnectionLostHandler":           reflect.ValueOf(mqtt.DefaultConnectionLostHandler),
			"ERR":                                    reflect.ValueOf(mqtt.ERR),
			"ERROR":                                  reflect.ValueOf(&mqtt.ERROR).Elem(),
			"ErrInvalidQos":                          reflect.ValueOf(&mqtt.ErrInvalidQos).Elem(),
			"ErrInvalidTopicEmptyString":             reflect.ValueOf(&mqtt.ErrInvalidTopicEmptyString).Elem(),
			"ErrInvalidTopicMultilevel":              reflect.ValueOf(&mqtt.ErrInvalidTopicMultilevel).Elem(),
			"ErrNotConnected":                        reflect.ValueOf(&mqtt.ErrNotConnected).Elem(),
			"MES":                                    reflect.ValueOf(mqtt.MES),
			"MID":                                    reflect.ValueOf(mqtt.MID),
			"NET":                                    reflect.ValueOf(mqtt.NET),
			"NewClient":                              reflect.ValueOf(mqtt.NewClient),
			"NewClientOptions":                       reflect.ValueOf(mqtt.NewClientOptions),
			"NewFileStore":                           reflect.ValueOf(mqtt.NewFileStore),
			"NewMemoryStore":                         reflect.ValueOf(mqtt.NewMemoryStore),
			"NewOptionsReader":                       reflect.ValueOf(mqtt.NewOptionsReader),
			"NewOrderedMemoryStore":                  reflect.ValueOf(mqtt.NewOrderedMemoryStore),
			"NewWebsocket":                           reflect.ValueOf(mqtt.NewWebsocket),
			"PNG":                                    reflect.ValueOf(mqtt.PNG),
			"ROU":                                    reflect.ValueOf(mqtt.ROU),
			"STA":                                    reflect.ValueOf(mqtt.STA),
			"STR":                                    reflect.ValueOf(mqtt.STR),
			"TST":                                    reflect.ValueOf(mqtt.TST),
			"TimedOut":                               reflect.ValueOf(&mqtt.TimedOut).Elem(),
			"WARN":                                   reflect.ValueOf(&mqtt.WARN).Elem(),
			"WaitTokenTimeout":                       reflect.ValueOf(mqtt.WaitTokenTimeout),

			// 类型
			"Client":                             reflect.ValueOf((*mqtt.Client)(nil)),
			"ClientOptions":                      reflect.ValueOf((*mqtt.ClientOptions)(nil)),
			"ClientOptionsReader":                reflect.ValueOf((*mqtt.ClientOptionsReader)(nil)),
			"ConnectToken":                       reflect.ValueOf((*mqtt.ConnectToken)(nil)),
			"ConnectionAttemptHandler":           reflect.ValueOf((*mqtt.ConnectionAttemptHandler)(nil)),
			"ConnectionLostHandler":              reflect.ValueOf((*mqtt.ConnectionLostHandler)(nil)),
			"ConnectionNotification":             reflect.ValueOf((*mqtt.ConnectionNotification)(nil)),
			"ConnectionNotificationBroker":       reflect.ValueOf((*mqtt.ConnectionNotificationBroker)(nil)),
			"ConnectionNotificationBrokerFailed": reflect.ValueOf((*mqtt.ConnectionNotificationBrokerFailed)(nil)),
			"ConnectionNotificationConnected":    reflect.ValueOf((*mqtt.ConnectionNotificationConnected)(nil)),
			"ConnectionNotificationConnecting":   reflect.ValueOf((*mqtt.ConnectionNotificationConnecting)(nil)),
			"ConnectionNotificationFailed":       reflect.ValueOf((*mqtt.ConnectionNotificationFailed)(nil)),
			"ConnectionNotificationHandler":      reflect.ValueOf((*mqtt.ConnectionNotificationHandler)(nil)),
			"ConnectionNotificationLost":         reflect.ValueOf((*mqtt.ConnectionNotificationLost)(nil)),
			"ConnectionNotificationType":         reflect.ValueOf((*mqtt.ConnectionNotificationType)(nil)),
			"CredentialsProvider":                reflect.ValueOf((*mqtt.CredentialsProvider)(nil)),
			"DisconnectToken":                    reflect.ValueOf((*mqtt.DisconnectToken)(nil)),
			"DummyToken":                         reflect.ValueOf((*mqtt.DummyToken)(nil)),
			"FileStore":                          reflect.ValueOf((*mqtt.FileStore)(nil)),
			"Logger":                             reflect.ValueOf((*mqtt.Logger)(nil)),
			"MId":                                reflect.ValueOf((*mqtt.MId)(nil)),
			"MemoryStore":                        reflect.ValueOf((*mqtt.MemoryStore)(nil)),
			"Message":                            reflect.ValueOf((*mqtt.Message)(nil)),
			"MessageHandler":                     reflect.ValueOf((*mqtt.MessageHandler)(nil)),
			"NOOPLogger":                         reflect.ValueOf((*mqtt.NOOPLogger)(nil)),
			"OnConnectHandler":                   reflect.ValueOf((*mqtt.OnConnectHandler)(nil)),
			"OpenConnectionFunc":                 reflect.ValueOf((*mqtt.OpenConnectionFunc)(nil)),
			"OrderedMemoryStore":                 reflect.ValueOf((*mqtt.OrderedMemoryStore)(nil)),
			"PacketAndToken":                     reflect.ValueOf((*mqtt.PacketAndToken)(nil)),
			"PlaceHolderToken":                   reflect.ValueOf((*mqtt.PlaceHolderToken)(nil)),
			"ProxyFunction":                      reflect.ValueOf((*mqtt.ProxyFunction)(nil)),
			"PublishToken":                       reflect.ValueOf((*mqtt.PublishToken)(nil)),
			"ReconnectHandler":                   reflect.ValueOf((*mqtt.ReconnectHandler)(nil)),
			"Store":                              reflect.ValueOf((*mqtt.Store)(nil)),
			"SubscribeToken":                     reflect.ValueOf((*mqtt.SubscribeToken)(nil)),
			"Token":                              reflect.ValueOf((*mqtt.Token)(nil)),
			"TokenErrorSetter":                   reflect.ValueOf((*mqtt.TokenErrorSetter)(nil)),
			"UnsubscribeToken":                   reflect.ValueOf((*mqtt.UnsubscribeToken)(nil)),
			"WebsocketOptions":                   reflect.ValueOf((*mqtt.WebsocketOptions)(nil)),

			// 接口 wrapper
			"_Client":                 reflect.ValueOf((*_github_com_eclipse_paho_mqtt_golang_Client)(nil)),
			"_ConnectionNotification": reflect.ValueOf((*_github_com_eclipse_paho_mqtt_golang_ConnectionNotification)(nil)),
			"_Logger":                 reflect.ValueOf((*_github_com_eclipse_paho_mqtt_golang_Logger)(nil)),
			"_Message":                reflect.ValueOf((*_github_com_eclipse_paho_mqtt_golang_Message)(nil)),
			"_Store":                  reflect.ValueOf((*_github_com_eclipse_paho_mqtt_golang_Store)(nil)),
			"_Token":                  reflect.ValueOf((*_github_com_eclipse_paho_mqtt_golang_Token)(nil)),
			"_TokenErrorSetter":       reflect.ValueOf((*_github_com_eclipse_paho_mqtt_golang_TokenErrorSetter)(nil)),
		},
	}
}

type _github_com_eclipse_paho_mqtt_golang_Client struct {
	IValue             interface{}
	WAddRoute          func(topic string, callback mqtt.MessageHandler)
	WConnect           func() mqtt.Token
	WDisconnect        func(quiesce uint)
	WIsConnected       func() bool
	WIsConnectionOpen  func() bool
	WOptionsReader     func() mqtt.ClientOptionsReader
	WPublish           func(topic string, qos byte, retained bool, payload interface{}) mqtt.Token
	WSubscribe         func(topic string, qos byte, callback mqtt.MessageHandler) mqtt.Token
	WSubscribeMultiple func(filters map[string]byte, callback mqtt.MessageHandler) mqtt.Token
	WUnsubscribe       func(topics ...string) mqtt.Token
}

func (W _github_com_eclipse_paho_mqtt_golang_Client) AddRoute(topic string, callback mqtt.MessageHandler) {
	W.WAddRoute(topic, callback)
}
func (W _github_com_eclipse_paho_mqtt_golang_Client) Connect() mqtt.Token {
	return W.WConnect()
}
func (W _github_com_eclipse_paho_mqtt_golang_Client) Disconnect(quiesce uint) {
	W.WDisconnect(quiesce)
}
func (W _github_com_eclipse_paho_mqtt_golang_Client) IsConnected() bool {
	return W.WIsConnected()
}
func (W _github_com_eclipse_paho_mqtt_golang_Client) IsConnectionOpen() bool {
	return W.WIsConnectionOpen()
}
func (W _github_com_eclipse_paho_mqtt_golang_Client) OptionsReader() mqtt.ClientOptionsReader {
	return W.WOptionsReader()
}
func (W _github_com_eclipse_paho_mqtt_golang_Client) Publish(topic string, qos byte, retained bool, payload interface{}) mqtt.Token {
	return W.WPublish(topic, qos, retained, payload)
}
func (W _github_com_eclipse_paho_mqtt_golang_Client) Subscribe(topic string, qos byte, callback mqtt.MessageHandler) mqtt.Token {
	return W.WSubscribe(topic, qos, callback)
}
func (W _github_com_eclipse_paho_mqtt_golang_Client) SubscribeMultiple(filters map[string]byte, callback mqtt.MessageHandler) mqtt.Token {
	return W.WSubscribeMultiple(filters, callback)
}
func (W _github_com_eclipse_paho_mqtt_golang_Client) Unsubscribe(topics ...string) mqtt.Token {
	return W.WUnsubscribe(topics...)
}

type _github_com_eclipse_paho_mqtt_golang_ConnectionNotification struct {
	IValue interface{}
	WType  func() mqtt.ConnectionNotificationType
}

func (W _github_com_eclipse_paho_mqtt_golang_ConnectionNotification) Type() mqtt.ConnectionNotificationType {
	return W.WType()
}

type _github_com_eclipse_paho_mqtt_golang_Logger struct {
	IValue   interface{}
	WPrintf  func(format string, v ...interface{})
	WPrintln func(v ...interface{})
}

func (W _github_com_eclipse_paho_mqtt_golang_Logger) Printf(format string, v ...interface{}) {
	W.WPrintf(format, v...)
}
func (W _github_com_eclipse_paho_mqtt_golang_Logger) Println(v ...interface{}) {
	W.WPrintln(v...)
}

type _github_com_eclipse_paho_mqtt_golang_Message struct {
	IValue     interface{}
	WAck       func()
	WDuplicate func() bool
	WMessageID func() uint16
	WPayload   func() []byte
	WQos       func() byte
	WRetained  func() bool
	WTopic     func() string
}

func (W _github_com_eclipse_paho_mqtt_golang_Message) Ack() {
	W.WAck()
}
func (W _github_com_eclipse_paho_mqtt_golang_Message) Duplicate() bool {
	return W.WDuplicate()
}
func (W _github_com_eclipse_paho_mqtt_golang_Message) MessageID() uint16 {
	return W.WMessageID()
}
func (W _github_com_eclipse_paho_mqtt_golang_Message) Payload() []byte {
	return W.WPayload()
}
func (W _github_com_eclipse_paho_mqtt_golang_Message) Qos() byte {
	return W.WQos()
}
func (W _github_com_eclipse_paho_mqtt_golang_Message) Retained() bool {
	return W.WRetained()
}
func (W _github_com_eclipse_paho_mqtt_golang_Message) Topic() string {
	return W.WTopic()
}

type _github_com_eclipse_paho_mqtt_golang_Store struct {
	IValue interface{}
	WAll   func() []string
	WClose func()
	WDel   func(key string)
	WGet   func(key string) packets.ControlPacket
	WOpen  func()
	WPut   func(key string, message packets.ControlPacket)
	WReset func()
}

func (W _github_com_eclipse_paho_mqtt_golang_Store) All() []string {
	return W.WAll()
}
func (W _github_com_eclipse_paho_mqtt_golang_Store) Close() {
	W.WClose()
}
func (W _github_com_eclipse_paho_mqtt_golang_Store) Del(key string) {
	W.WDel(key)
}
func (W _github_com_eclipse_paho_mqtt_golang_Store) Get(key string) packets.ControlPacket {
	return W.WGet(key)
}
func (W _github_com_eclipse_paho_mqtt_golang_Store) Open() {
	W.WOpen()
}
func (W _github_com_eclipse_paho_mqtt_golang_Store) Put(key string, message packets.ControlPacket) {
	W.WPut(key, message)
}
func (W _github_com_eclipse_paho_mqtt_golang_Store) Reset() {
	W.WReset()
}

type _github_com_eclipse_paho_mqtt_golang_Token struct {
	IValue       interface{}
	WDone        func() <-chan struct{}
	WError       func() error
	WWait        func() bool
	WWaitTimeout func(a0 time.Duration) bool
}

func (W _github_com_eclipse_paho_mqtt_golang_Token) Done() <-chan struct{} {
	return W.WDone()
}
func (W _github_com_eclipse_paho_mqtt_golang_Token) Error() error {
	return W.WError()
}
func (W _github_com_eclipse_paho_mqtt_golang_Token) Wait() bool {
	return W.WWait()
}
func (W _github_com_eclipse_paho_mqtt_golang_Token) WaitTimeout(a0 time.Duration) bool {
	return W.WWaitTimeout(a0)
}

type _github_com_eclipse_paho_mqtt_golang_TokenErrorSetter struct {
	IValue interface{}
}
