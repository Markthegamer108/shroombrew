package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/wadpatch"
)

// Why a download could not start, as the console shows it: a code and the
// reason in words. The codes are the shop's own (SB-...), so nobody mistakes
// them for one of Nintendo's. No points have been taken when one appears.
type downloadProblem struct {
	Code   string
	Reason string // an archiveLiterals sentence, {n} is Status
	Status int
}

const (
	reasonWait        = "This software is large and is still being downloaded to the shop. Please try again in a minute."
	reasonNoAnswer    = "The server that stores this software is not answering. Please try again later."
	reasonServerError = "The server that stores this software reported error {n}. Please try again later."
	reasonGone        = "The file is no longer on the server that stores this software."
	reasonDamaged     = "The file is damaged or is not the software it should be."
	reasonShopDisk    = "The shop could not save the file on its own server. Please try again later."
	reasonTooBig      = "This software is too large for the Wii System Memory."
	reasonNoIOS       = "This software needs system software that does not exist on the Wii U."
	reasonNoCopy      = "The shop has no working copy of this software at the moment."
	reasonStart       = "The shop could not start this download. Please try again in a minute."
)

func problemFor(err error) downloadProblem {
	var source *wadpatch.SourceError
	var file *os.PathError
	var link *os.LinkError
	var network net.Error
	switch {
	case errors.Is(err, errStillPreparing):
		return downloadProblem{Code: "SB-101", Reason: reasonWait}
	case errors.As(err, &source) && source.Gone():
		return downloadProblem{Code: "SB-104", Reason: reasonGone}
	case errors.As(err, &source) && source.Status >= 400:
		return downloadProblem{Code: "SB-103", Reason: reasonServerError, Status: source.Status}
	case errors.As(err, &file), errors.As(err, &link):
		return downloadProblem{Code: "SB-106", Reason: reasonShopDisk}
	case source != nil, errors.As(err, &network), errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return downloadProblem{Code: "SB-102", Reason: reasonNoAnswer}
	}
	return downloadProblem{Code: "SB-105", Reason: reasonDamaged}
}

// consoleProblem is why the asking console can't be offered a release at all.
func (s *storefront) consoleProblem(r *http.Request, app catalogApp) downloadProblem {
	switch {
	case needsMissingIOS(r, app):
		return downloadProblem{Code: "SB-108", Reason: reasonNoIOS}
	case app.Size > maxInstallBytes:
		return downloadProblem{Code: "SB-107", Reason: reasonTooBig}
	}
	return downloadProblem{Code: "SB-109", Reason: reasonNoCopy}
}

func writeDownloadProblem(w http.ResponseWriter, r *http.Request, app catalogApp, points int, p downloadProblem, cause error) {
	log.Printf("download error %s for %s (%s): %v", p.Code, app.Slug, classicTitleIDForApp(app), cause)
	writeArchivedCheckout(w, r, archivedCheckoutData{Page: "B_10", Name: app.Name, Balance: points, Back: r.URL.Path,
		Message: p.Reason, ErrorCode: p.Code, ErrorStatus: p.Status})
}
