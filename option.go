package httpc

import "net/url"

type Options struct {
	reply   any
	queries url.Values
}

type HttpOption func(*Options)

func WithReply(reply any) HttpOption {
	return func(o *Options) {
		o.reply = reply
	}
}

func WithQueries(queries url.Values) HttpOption {
	return func(o *Options) {
		o.queries = queries
	}
}
