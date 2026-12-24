module github.com/Markthegamer108/wii-shroombrew-channel

go 1.26.0

// The security fixes in x/text, x/image and x/net need go 1.26. The runtime
// keeps the defaults the old go 1.18 line gave it: real Wiis need tls10server,
// tlsrsakex and tls3des, and the routes were written for the Go 1.21 ServeMux.
// The three limits came to Go later against memory-exhaustion attacks
// (cookies, query parameters, Range headers); the shop never comes close.
godebug (
	default=go1.18
	httpcookiemaxnum=3000
	httpservecontentmaxranges=200
	urlmaxqueryparams=10000
)

require (
	github.com/OpenShopChannel/V1TicketGenerator v0.0.0-20221103013129-b7ba13a5f57a
	github.com/RiiConnect24/wiino v0.0.0-20210419165641-a2614cecbcca
	github.com/antchfx/xmlquery v1.3.11
	github.com/jackc/pgconn v1.14.3
	github.com/jackc/pgx/v4 v4.18.3
	github.com/logrusorgru/aurora/v3 v3.0.0
	github.com/wii-tools/arclib v1.1.0
	github.com/wii-tools/libtpl v0.0.0-20240108143603-e66a8e51037d
	github.com/wii-tools/lzx v0.0.0-20231115152519-4c1183c96cc6
	github.com/wii-tools/wadlib v0.3.1
	golang.org/x/image v0.39.0
)

require (
	github.com/antchfx/xpath v1.3.6 // indirect
	github.com/golang/groupcache v0.0.0-20200121045136-8c9f03a8e57e // indirect
	github.com/jackc/chunkreader/v2 v2.0.1 // indirect
	github.com/jackc/pgio v1.0.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgproto3/v2 v2.3.3 // indirect
	github.com/jackc/pgservicefile v0.0.0-20221227161230-091c0ba34f0a // indirect
	github.com/jackc/pgtype v1.14.0 // indirect
	github.com/jackc/puddle v1.3.0 // indirect
	golang.org/x/crypto v0.60.0 // indirect
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)
