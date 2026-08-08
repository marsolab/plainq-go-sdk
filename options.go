package plainq

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

// Option configures a Client.
type Option func(*options)

type options struct {
	credentials     credentials.TransportCredentials
	interceptors    []grpc.UnaryClientInterceptor
	dialOptions     []grpc.DialOption
	userAgent       string
	registerVTCodec bool
}

func defaultOptions() options {
	return options{
		credentials:     insecure.NewCredentials(),
		interceptors:    make([]grpc.UnaryClientInterceptor, 0, 4),
		registerVTCodec: true,
	}
}

// WithTransportCredentials sets the gRPC transport credentials.
// The default is insecure (plaintext) credentials.
func WithTransportCredentials(creds credentials.TransportCredentials) Option {
	return func(o *options) {
		if creds != nil {
			o.credentials = creds
		}
	}
}

// WithUnaryInterceptor appends a unary client interceptor.
func WithUnaryInterceptor(interceptor grpc.UnaryClientInterceptor) Option {
	return func(o *options) {
		if interceptor != nil {
			o.interceptors = append(o.interceptors, interceptor)
		}
	}
}

// WithUserAgent sets the gRPC user-agent header.
func WithUserAgent(userAgent string) Option {
	return func(o *options) {
		o.userAgent = userAgent
	}
}

// WithDialOptions appends raw grpc.DialOption values.
func WithDialOptions(dialOpts ...grpc.DialOption) Option {
	return func(o *options) {
		o.dialOptions = append(o.dialOptions, dialOpts...)
	}
}

// WithVTProtobufCodec controls whether the vtprotobuf gRPC codec is registered.
// It is enabled by default. Disable it only when another codec registration
// strategy is already in place for the process.
func WithVTProtobufCodec(enabled bool) Option {
	return func(o *options) {
		o.registerVTCodec = enabled
	}
}
