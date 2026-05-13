// Copyright 2024 Manu Martinez-Almeida. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package gin

// Common HTTP header names used throughout the package. Centralising them avoids
// scattered string literals and reduces the risk of typos.
const (
	HeaderAuthorization      = "Authorization"
	HeaderWWWAuthenticate    = "WWW-Authenticate"
	HeaderProxyAuthorization = "Proxy-Authorization"
	HeaderProxyAuthenticate  = "Proxy-Authenticate"
	HeaderContentType        = "Content-Type"
	HeaderAccept             = "Accept"
)
