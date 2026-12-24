package main

// The public website shows the whole shop to people without a Wii. Two sets of
// Nintendo's archived screens ask for things nobody should type into it, so a
// PC never gets them in working order.

import (
	"net"
	"net/http"
	"path"
	"strings"
)

// publicPreview reports a request for the public website. Everything made for
// the preview of a console without a Wii applies there only; what consoles get
// from oss-auth must never change with it.
func publicPreview(r *http.Request) bool {
	host := strings.ToLower(r.Host)
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	return host == "localhost" || host == "shroombrew.org" || strings.HasSuffix(host, ".shroombrew.org")
}

// archivedPointsPage reports Nintendo's original Wii Points screens, among
// them a credit card form. The shop's own /points screens replaced them and
// take no card.
func archivedPointsPage(p string) bool {
	p = path.Clean(p)
	return strings.HasPrefix(p, "/oss/serv/P_")
}

func previewPages(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if publicPreview(r) && archivedPointsPage(r.URL.Path) && !isWiiClient(r) {
			http.Redirect(w, r, "/points", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// previewNoSecrets shows the Club Nintendo link screen (S_02) as it was, but
// takes no user name or password.
const previewNoSecrets = `<script type="text/javascript">(function(){var f=document.getElementsByTagName('input');for(var i=0;i<f.length;i++)if(/^(text|password)$/i.test(f[i].type)){f[i].value='';f[i].disabled=true;f[i].onclick=f[i].onmousedown=f[i].onfocus=null;}})();</script>`

// previewLook gives a browser the two things a Wii has by itself: one font for
// all text, and no black frame around the box that has the focus.
const previewLook = `<style type="text/css">body,input,textarea{font-family:"Wii NTLG PGothic JPN Regular",sans-serif}#messageTextarea,#messageTextarea2{font-family:"Wii NTLG PGothic JPN Regular",sans-serif!important;border:0}*:focus{outline:none}textarea{resize:none}</style>`
