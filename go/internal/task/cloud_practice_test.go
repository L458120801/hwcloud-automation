package task

import "testing"

func TestIsHuaweiLoginURL(t *testing.T) {
	for _, test := range []struct {
		url  string
		want bool
	}{
		{url: "https://auth.huaweicloud.com/authui/login.html", want: true},
		{url: "https://id1.cloud.huawei.com/oauth/authorize", want: true},
		{url: "https://uniportal.huawei.com/login", want: true},
		{url: "https://example.com/authui/redirect", want: true},
		{url: "https://devstation.developer.huaweicloud.com/aidevspace", want: false},
		{url: "https://grow.developer.huaweicloud.com/", want: false},
	} {
		t.Run(test.url, func(t *testing.T) {
			if got := isHuaweiLoginURL(test.url); got != test.want {
				t.Fatalf("isHuaweiLoginURL(%q) = %v, want %v", test.url, got, test.want)
			}
		})
	}
}
