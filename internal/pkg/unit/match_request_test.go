package unit

import (
	"testing"

	"github.com/getyourguide/istio-config-validator/internal/pkg/parser"
	networkingv1alpha3 "istio.io/api/networking/v1alpha3"
)

func Test_matchRequest(t *testing.T) {
	type args struct {
		input            parser.Input
		httpMatchRequest *networkingv1alpha3.HTTPMatchRequest
	}
	tests := []struct {
		name    string
		args    args
		want    bool
		wantErr bool
	}{{
		name: "no match conditions should always match",
		args: args{
			input:            parser.Input{Authority: "www.example.com", URI: "/", Method: "GET"},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{},
		},
		want:    true,
		wantErr: false,
	}, {
		name: "single match exact (true)",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/exac", Method: "GET"},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Uri: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Exact{
						Exact: "/exac",
					},
				},
			},
		},
		want:    true,
		wantErr: false,
	}, {
		name: "single match exact (false)",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/exac", Method: "GET"},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Uri: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Exact{
						Exact: "/exac/",
					},
				},
			},
		},
		want:    false,
		wantErr: false,
	}, {
		name: "single match prefix (true)",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/prefix/anotherpath", Method: "GET"},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Uri: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Prefix{
						Prefix: "/prefix",
					},
				},
			},
		},
		want:    true,
		wantErr: false,
	}, {
		name: "single match prefix (false)",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/not-prefix/anotherpath", Method: "GET"},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Uri: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Prefix{
						Prefix: "/prefix",
					},
				},
			},
		},
		want:    false,
		wantErr: false,
	}, {
		name: "single match regex (true)",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/regex/", Method: "POST"},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Uri: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Regex{
						Regex: "^/reg.+?(/)$",
					},
				},
			},
		},
		want:    true,
		wantErr: false,
	}, {
		name: "single match invalid Authority regex",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/regex/test", Method: "POST"},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Authority: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Regex{
						Regex: "example(",
					},
				},
			},
		},
		want:    false,
		wantErr: true,
	}, {
		name: "single match invalid Method regex",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/regex/test", Method: "POST"},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Method: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Regex{
						Regex: "P(OS|U]T",
					},
				},
			},
		},
		want:    false,
		wantErr: true,
	}, {
		name: "single match invalid URI regex",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/regex/test", Method: "POST"},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Uri: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Regex{
						Regex: "/reg.+?(/",
					},
				},
			},
		},
		want:    false,
		wantErr: true,
	}, {
		name: "single match non-existing Header regex",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/regex/test", Method: "POST", Headers: map[string]string{"x-header-test": "foo"}},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Headers: map[string]*networkingv1alpha3.StringMatch{
					"x-header-not-found": {
						MatchType: &networkingv1alpha3.StringMatch_Regex{
							Regex: ".*",
						},
					},
				},
			},
		},
		want:    false,
		wantErr: false,
	}, {
		name: "single match invalid Header regex",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/regex/test", Method: "POST", Headers: map[string]string{"x-header-test": "foo"}},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Headers: map[string]*networkingv1alpha3.StringMatch{
					"x-header-test": {
						MatchType: &networkingv1alpha3.StringMatch_Regex{
							Regex: "(",
						},
					},
				},
			},
		},
		want:    false,
		wantErr: true,
	}, {
		name: "single match regex (false)",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/not-regex/test", Method: "PATCH"},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Uri: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Regex{
						Regex: "/reg(/)",
					},
				},
			},
		},
		want:    false,
		wantErr: false,
	}, {
		name: "single match partial regex (false)",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/regex", Method: "PATCH"},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Uri: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Regex{
						Regex: "/reg",
					},
				},
			},
		},
		want:    false,
		wantErr: false,
	}, {
		name: "multiple match exact, prefix and regex (true)",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/prefix/anotherpath", Method: "GET"},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Authority: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Regex{
						Regex: "(www.)example.com",
					},
				},
				Uri: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Prefix{
						Prefix: "/prefix",
					},
				},
				Method: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Exact{
						Exact: "GET",
					},
				},
			},
		},
		want:    true,
		wantErr: false,
	}, {
		name: "multiple match exact, prefix and regex (false)",
		args: args{
			input: parser.Input{Authority: "www.example.co", URI: "/prefix/anotherpath", Method: "GET"},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Authority: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Regex{
						Regex: "(www.)example.com",
					},
				},
				Uri: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Prefix{
						Prefix: "/prefix",
					},
				},
				Method: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Exact{
						Exact: "GET",
					},
				},
			},
		},
		want:    false,
		wantErr: false,
	}, {
		name: "multiple match in headers, regex, prefix, exact (true)",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/", Method: "GET", Headers: map[string]string{
				"x-header-exact":  "exact",
				"x-header-prefix": "prefix-something",
				"x-header-regex":  "capture-this-regex",
			}},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Authority: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Regex{
						Regex: "(www.)example.com",
					},
				},
				Headers: map[string]*networkingv1alpha3.StringMatch{
					"x-header-prefix": {
						MatchType: &networkingv1alpha3.StringMatch_Prefix{
							Prefix: "prefix-",
						},
					},
					"x-header-exact": {
						MatchType: &networkingv1alpha3.StringMatch_Exact{
							Exact: "exact",
						},
					},
					"x-header-regex": {
						MatchType: &networkingv1alpha3.StringMatch_Regex{
							Regex: ".+?-this-.+?",
						},
					},
				},
			},
		},
		want:    true,
		wantErr: false,
	}, {
		name: "multiple match in headers, regex, prefix, exact (false)",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/", Method: "GET", Headers: map[string]string{
				"x-header-exact":  "exact",
				"x-header-prefix": "prefix-something",
				"x-header-regex":  "capture-this-regex",
			}},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Authority: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Regex{
						Regex: "(www.)example.com",
					},
				},
				Headers: map[string]*networkingv1alpha3.StringMatch{
					"x-header-prefix": {
						MatchType: &networkingv1alpha3.StringMatch_Prefix{
							Prefix: "not-prefix-",
						},
					},
					"x-header-exact": {
						MatchType: &networkingv1alpha3.StringMatch_Exact{
							Exact: "exact",
						},
					},
					"x-header-regex": {
						MatchType: &networkingv1alpha3.StringMatch_Regex{
							Regex: ".+?-this-.+?",
						},
					},
				},
			},
		},
		want:    false,
		wantErr: false,
	}, {
		name: "query param exact (true)",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/", Method: "GET", QueryParams: map[string]string{"flavour": "vanilla"}},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				QueryParams: map[string]*networkingv1alpha3.StringMatch{
					"flavour": {MatchType: &networkingv1alpha3.StringMatch_Exact{Exact: "vanilla"}},
				},
			},
		},
		want:    true,
		wantErr: false,
	}, {
		name: "query param exact (false)",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/", Method: "GET", QueryParams: map[string]string{"flavour": "chocolate"}},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				QueryParams: map[string]*networkingv1alpha3.StringMatch{
					"flavour": {MatchType: &networkingv1alpha3.StringMatch_Exact{Exact: "vanilla"}},
				},
			},
		},
		want:    false,
		wantErr: false,
	}, {
		name: "query param absent from the request does not match",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/", Method: "GET"},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				QueryParams: map[string]*networkingv1alpha3.StringMatch{
					"flavour": {MatchType: &networkingv1alpha3.StringMatch_Exact{Exact: "vanilla"}},
				},
			},
		},
		want:    false,
		wantErr: false,
	}, {
		name: "query param regex is anchored, so a longer value does not match",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/", Method: "GET", QueryParams: map[string]string{"id": "1234567"}},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				QueryParams: map[string]*networkingv1alpha3.StringMatch{
					"id": {MatchType: &networkingv1alpha3.StringMatch_Regex{Regex: "123456"}},
				},
			},
		},
		want:    false,
		wantErr: false,
	}, {
		name: "query param prefix (true)",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/", Method: "GET", QueryParams: map[string]string{"key": "abc"}},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				QueryParams: map[string]*networkingv1alpha3.StringMatch{
					"key": {MatchType: &networkingv1alpha3.StringMatch_Prefix{Prefix: "ab"}},
				},
			},
		},
		want:    true,
		wantErr: false,
	}, {
		name: "query param combined with uri, both must hold",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/other", Method: "GET", QueryParams: map[string]string{"flavour": "vanilla"}},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				Uri: &networkingv1alpha3.StringMatch{
					MatchType: &networkingv1alpha3.StringMatch_Exact{Exact: "/"},
				},
				QueryParams: map[string]*networkingv1alpha3.StringMatch{
					"flavour": {MatchType: &networkingv1alpha3.StringMatch_Exact{Exact: "vanilla"}},
				},
			},
		},
		want:    false,
		wantErr: false,
	}, {
		name: "query param present with no value matches exact empty",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/", Method: "GET", QueryParams: map[string]string{"flag": ""}},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				QueryParams: map[string]*networkingv1alpha3.StringMatch{
					"flag": {MatchType: &networkingv1alpha3.StringMatch_Exact{Exact: ""}},
				},
			},
		},
		want:    true,
		wantErr: false,
	}, {
		name: "exact empty does not match a parameter that carries a value",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/", Method: "GET", QueryParams: map[string]string{"flag": "on"}},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				QueryParams: map[string]*networkingv1alpha3.StringMatch{
					"flag": {MatchType: &networkingv1alpha3.StringMatch_Exact{Exact: ""}},
				},
			},
		},
		want:    false,
		wantErr: false,
	}, {
		name: "exact empty still does not match a parameter that is absent",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/", Method: "GET"},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				QueryParams: map[string]*networkingv1alpha3.StringMatch{
					"flag": {MatchType: &networkingv1alpha3.StringMatch_Exact{Exact: ""}},
				},
			},
		},
		want:    false,
		wantErr: false,
	}, {
		name: "an empty prefix matches any value",
		args: args{
			input: parser.Input{Authority: "www.example.com", URI: "/", Method: "GET", QueryParams: map[string]string{"flag": "anything"}},
			httpMatchRequest: &networkingv1alpha3.HTTPMatchRequest{
				QueryParams: map[string]*networkingv1alpha3.StringMatch{
					"flag": {MatchType: &networkingv1alpha3.StringMatch_Prefix{Prefix: ""}},
				},
			},
		},
		want:    true,
		wantErr: false,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := matchRequest(tt.args.input, tt.args.httpMatchRequest)
			if (err != nil) != tt.wantErr {
				t.Errorf("matchRequest() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("matchRequest() = %v, want %v", got, tt.want)
			}
		})
	}
}
