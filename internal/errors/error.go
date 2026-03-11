package errors

const (
	// Коды внутренних ошибок для создания и дальнейшего анализа ошибки на слое БЛ при необходимости
	CodeNotFound      InternalErrorCode = "NotFound"
	CodeAlreadyExists InternalErrorCode = "AlreadyExists"
	CodeInternalError InternalErrorCode = "InternalError"

	// Коды дополнительных параметров
	ParamHttpStatus        ParamCode = "HttpStatus"
	ParamMessage           ParamCode = "Message"
	ParamExternalErrorCode ParamCode = "ExternalErrorCode"
)

type InternalErrorCode string

type ParamCode string

type Param struct {
	Key   ParamCode
	Value interface{}
}

// WithMessage Вспомогательная функция для конструктора ошибок - New
func WithMessage(message string) Param {
	return Param{
		Key:   ParamMessage,
		Value: message,
	}
}

func WithHttpStatus(status int) Param {
	panic("implement me") // TODO
}

func WithExternalErrorCode(code string) Param {
	panic("implement me") // TODO
}

type Error struct {
	code       InternalErrorCode
	message    string
	params     map[Param]interface{}
	cause      error
	stackTrace []string
}

func (e Error) Error() string {
	panic("implement me") // TODO
}

func (e Error) Trace() string {
	panic("implement me") // TODO
}

// New конструктор новой ошибки
func New(code InternalErrorCode, params ...Param) error {
	panic("implement me") // TODO
}

// Wrap создать ошибку на базе существующей
func Wrap(err error, code InternalErrorCode, params ...Param) error {
	panic("implement me") // TODO
}

// Is проверяет была ли ошибка создана как внутренняя
func Is(err error, code InternalErrorCode) bool {
	panic("implement me") // TODO
}
