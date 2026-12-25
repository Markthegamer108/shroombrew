package main

import (
	"bytes"
	"embed"
	"encoding/hex"
	"html/template"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed shop/archive
var archivedShopFiles embed.FS

var archivedShopTemplates = template.Must(template.ParseFS(archivedShopFiles, "shop/archive/*.html"))

type archivedCheckoutData struct {
	Page, Name, Controllers, CSRF, Action, Back, Next, Job, State, Message, Code, Mode string
	// ErrorCode and ErrorStatus come with a Message that says why a download
	// could not start (download_errors.go).
	ErrorCode   string
	ErrorStatus int
	// ControllerIcons are B_08's controller images (banner/B_08_<key>.gif)
	// and ControllerExtra its second note; see controllerIcons.
	ControllerIcons           []string
	ControllerExtra           string
	Balance, Price, Remaining int
	// FSBlocks is the channel's size on the console in 16 KB filesystem blocks;
	// the confirmation page shows it in 128 KB Wii blocks like the original.
	FSBlocks                            int
	TitleID, Destination, ServiceDomain string
	// HomeMenu asks an SD Card download to also leave the channel in Wii
	// System Memory, so it appears on the Wii Menu (the homebrew question
	// after the SD Card choice).
	HomeMenu bool
	// Recipe is the server-controlled patch recipe selected for a native
	// download. It is encoded in the CCS content prefix so same-title-ID
	// releases (YouTube regions, Wii Room languages, ...) never cross.
	Recipe string
	// TitleVersion is remembered in the browser when a PC download completes so
	// the title detail page can show Downloaded/Updated on return.
	TitleVersion int
	// FreeBlocks is the console's open Wii system-memory blocks (2163 by
	// default). The confirmation page checks it before starting a download.
	FreeBlocks int
	// Licensed selects the real-shop "software" wording on B_09 instead of
	// the homebrew package wording.
	Licensed bool
	// Points page: translated strings, the public website address and a
	// one-line result message (Flash) shown after a card is entered.
	T        map[string]string
	D        map[string]string // English -> translated text for the page script
	Site     string
	Flash    template.HTML
	FlashBad bool
	// Card is the Wii Points card artwork for the console's region.
	Card string
	// Add Wii Points screens (points_flow.go): the amount being added or on
	// the card, P_06's buttons and balance limit, the made-up card P_08 shows
	// (CardNumber is the entered number on P_04), and P_15's new balance.
	Points, NewBalance, Cap                         int
	Options                                         []pointsOption
	CardNumber, CardType, CardExpMonth, CardExpYear string
	CardCode                                        string
}

// Only return to a known local title checkout after adding free points.
func archivedPointsReturn(r *http.Request) string {
	value := r.URL.Query().Get("return")
	title := strings.TrimPrefix(strings.TrimSuffix(value, "?confirm=1"), "/wii-install/title/")
	if strings.HasPrefix(value, "/wii-install/title/") && len(title) == 16 {
		if _, err := hex.DecodeString(title); err == nil {
			return "/wii-install/title/" + strings.ToUpper(title) + "?confirm=1"
		}
	}
	return "/oss/serv/W_03.html"
}

// archiveLiterals maps every English sentence the archived checkout pages
// show (in their markup or in checkout.js) to its translation key. The page
// script looks text up in this table, so one dictionary translates both.
var archiveLiterals = map[string]string{
	"Selection Confirmation": "x_selconf", "Download this homebrew package for {n} Wii Points.": "x_buy",
	"Download this software for {n} Wii Points.": "x_buy_soft",
	"You need more Wii Points.":                  "x_need", "Download this software?": "x_confirm", "Delivery:": "x_delivery",
	"Destination:": "x_dest", "Card": "x_card", "Installation:": "x_install", "Manual": "x_manual",
	"Download": "x_download", "Add Wii Points": "c_title", "Back": "w_back", "Wii Points": "f_points",
	"Quit":                                 "c_quit",
	"Preparing software for your SD card.": "x_prep", "Preparing software for your Wii System Memory.": "x_prep_nand", "Your homebrew package is ready.": "x_ready",
	"Use Shroombrew Installer on your Wii, or": "x_useinst", "download the ZIP instead.": "x_zip",
	"Install on Wii": "x_inst_wii", "Install to SD Card": "x_inst_sd", "Your install code: {code}": "x_code",
	"Press HOME, open the Homebrew Channel, and launch Shroombrew Installer. Enter this code within 15 minutes. Keep your SD card inserted.": "x_press",
	"Need the installer?": "x_needinst", "Download Shroombrew Installer": "x_dlinst",
	"Connection interrupted. Return and try again.": "x_interrupted", "Package verified. Finishing...": "x_verified",
	"Download unavailable. No points were charged.": "x_failed", "Verifying software...": "x_verifying",
	"Downloading software...": "x_downloading", "Connecting. Please wait.": "x_connecting",
	"The package is unavailable. No points were charged.":             "x_unavail",
	"This download expired. Return to the shop and prepare it again.": "x_expired",
	"Download Software": "x_dl_title", "You are downloading": "x_ing", "Wii Points after Download:": "x_pts_after",
	"Blocks after Download:": "x_blocks_after", "Blocks": "x_blocks",
	"There is not enough space in the Wii System Memory.":                                                     "x_nospace",
	"Please note that Wii Points will not be deducted from your account until the transaction is successful.": "x_note",
	"Visit support.nintendo.com for assistance.":                                                              "x_support",
	"You can download this software again without using any Wii Points.":                                      "x_again",
	"This offer has expired.": "x_offer_exp", "You may no longer download a title for free.": "x_nofree",
	// native (on-console) download flow and the confirmation labels
	"Waiting for native EC progress...": "n_wait", "Native SD interface unavailable.": "n_nosd",
	"Insert an SD card before downloading.": "n_insert", "Install this app to SD Card?": "n_q_apps",
	"Download to SD Card?": "n_q_sd", "Download to Wii System Memory?": "n_q_nand",
	"Native channel installation. Do not turn off the console.": "n_dont_off",
	"Downloading software": "n_p_dl", "Checking registration": "n_p_check", "Registering console": "n_p_reg",
	"Syncing registration": "n_p_sync", "Starting SD installer": "n_p_start", "Preparing SD Card...": "n_prep_sd",
	"Transferring software to SD Card...": "n_transfer", "Do not remove the SD card.": "n_dont_remove",
	"Starting SD installation...": "n_start_inst", "Download complete.": "n_complete",
	"Installed to the SD Card Menu.": "n_inst_sd", "Installed to Wii System Memory.": "n_inst_nand",
	"The SD card was removed.": "n_sd_removed", "Starting the SD installer. Keep the SD card inserted.": "n_start_sd",
	"Download Confirmation": "n_confirm", "Current Wii Points:": "n_cur_pts", "Wii Points to Download:": "n_pts_dl",
	"Open Blocks:": "n_open_blocks", "Blocks to Download:": "n_blocks_dl", "Error Code:": "n_err",
	"Please note the following when downloading this software:": "n_note8",
	// B_10 result and error screens (native-download.js)
	"You downloaded": "x_downloaded", "Download successful!": "x_success",
	"Transaction failure.": "x_tx_fail", "Please wait a moment and try again.": "x_try_msg",
	"Try Again": "x_retry",
	// Dolphin: a refused install points to the PC code (pc_install.go)
	"This software could not be installed.":                     "x_pc_fail",
	"Playing in Dolphin? On your PC, open":                      "x_pc_dolphin",
	"and install it with Tools > Install WAD.":                  "x_pc_install",
	"Now downloading to an SD Card. Do not remove the SD Card.": "x_sd_ing",
	"SD Card Blocks after Download:":                            "x_sd_blocks_after",
	// Why a download could not start (download_errors.go)
	reasonWait: "x_e_wait", reasonNoAnswer: "x_e_noanswer", reasonServerError: "x_e_server",
	reasonGone: "x_e_gone", reasonDamaged: "x_e_damaged", reasonShopDisk: "x_e_disk",
	reasonTooBig: "x_e_toobig", reasonNoIOS: "x_e_noios", reasonNoCopy: "x_e_nocopy",
	reasonStart: "x_e_start", "The software package could not be downloaded or checked.": "x_e_package",
	"No points were charged.": "x_e_nocharge",
	"An SD Card process failed. The SD Card may have been removed and reinserted.": "x_sd_failed",
	"There is not enough space on the SD Card.":                                    "x_sd_full",
	"The card in the SD Card slot can't be used.":                                  "x_sd_bad",
	"The SD Card is locked. Please unlock it.":                                     "x_sd_locked",
	"This software is already on the SD Card.":                                     "x_sd_exists",
}

// archiveDictionary builds the English-to-translation table for one language.
// English needs none, and a missing translation simply keeps the English text.
func archiveDictionary(lang string) map[string]string {
	if lang == "en" {
		return nil
	}
	d := make(map[string]string, len(archiveLiterals))
	for en, key := range archiveLiterals {
		if s := tl(lang, key); s != key {
			d[en] = s
		}
	}
	return d
}

func writeArchivedCheckout(w http.ResponseWriter, r *http.Request, data archivedCheckoutData) {
	data.D = archiveDictionary(langFor(r))
	var body bytes.Buffer
	if err := archivedShopTemplates.ExecuteTemplate(&body, data.Page+".html", data); err != nil {
		http.Error(w, "Shop page unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Shroombrew-Checkout", "archive-2019")
	w.Write(body.Bytes())
}

var archivedShopAssetSrv = func() http.Handler {
	assets, _ := fs.Sub(archivedShopFiles, "shop/archive")
	return http.StripPrefix("/archive-shop/", newEmbedFiles(assets).handler())
}()

func archivedShopAsset(w http.ResponseWriter, r *http.Request) {
	// These files are baked into the binary, so their tags are valid until
	// the next deploy: revalidate with the tag instead of re-downloading
	// the whole checkout script or font.
	w.Header().Set("Cache-Control", "no-cache, must-revalidate")
	w.Header().Del("Pragma")
	archivedShopAssetSrv.ServeHTTP(w, r)
}
