package richerror

type Kind int

const (
	KindInvalid Kind = iota + 1
	KindForbidden
	KindNotFound
	KindUnexpected
)

type RichError struct {
	wrappedError error
	operation    string
	message      string
	kind         Kind
	meta         map[string]any
}

func New(operation string) RichError {
	return RichError{operation: operation}
}

func (r RichError) Error() string {
	if r.message == "" {
		return r.wrappedError.Error()
	}

	return r.message
}

// set richerror wrapped error
func (r RichError) WithError(err error) RichError {
	r.wrappedError = err
	return r
}

// set richerror message
func (r RichError) WithMessage(message string) RichError {
	r.message = message
	return r
}

// set richerror kind
func (r RichError) WithKind(kind Kind) RichError {
	r.kind = kind
	return r
}

// set richerror meta-data
func (r RichError) WithMeta(meta map[string]any) RichError {
	r.meta = meta
	return r
}

// return the kind value of the rich-error or its wrapped-error if it's a rich-error
func (r RichError) Kind() Kind {
	if r.kind != 0 {
		return r.kind
	}

	re, ok := r.wrappedError.(RichError)
	if !ok {
		return 0
	}

	return re.Kind()
}

// return the message of the rich-error or its wrapped-error message
func (r RichError) Message() string {
	if r.message != "" {
		return r.message
	}

	re, ok := r.wrappedError.(RichError)
	if ok {
		return re.Message()
	}

	if r.wrappedError != nil {
		return r.wrappedError.Error()
	}

	return ""
}
