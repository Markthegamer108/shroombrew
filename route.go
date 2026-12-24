package main

import (
	"errors"
	"fmt"

	"github.com/antchfx/xmlquery"
	"github.com/jackc/pgx/v4"
	"github.com/logrusorgru/aurora/v3"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
	"time"
)

// Route defines a header to be checked for actions, and an array of actions to handle.
type Route struct {
	HeaderName string
	Actions    []Action
}

// Action contains information about how a specified action should be handled.
type Action struct {
	ActionName          string
	Callback            func(e *Envelope)
	NeedsAuthentication bool
	ServiceType         string
}

// NewRoute produces a new route struct with appropriate header defaults.
func NewRoute() Route {
	return Route{
		HeaderName: "SOAPAction",
	}
}

// RoutingGroup defines a group of actions for a given service type.
type RoutingGroup struct {
	Route       *Route
	ServiceType string
}

// HandleGroup returns a routing group type for the given service type.
func (r *Route) HandleGroup(serviceType string) RoutingGroup {
	return RoutingGroup{
		Route:       r,
		ServiceType: serviceType,
	}
}

// Unauthenticated associates an action to a function to be handled without authentication.
func (r *RoutingGroup) Unauthenticated(action string, function func(e *Envelope)) {
	r.Route.Actions = append(r.Route.Actions, Action{
		ActionName:          action,
		Callback:            function,
		NeedsAuthentication: false,
		ServiceType:         r.ServiceType,
	})
}

// Authenticated associates an action to a function to be handled with authentication.
func (r *RoutingGroup) Authenticated(action string, function func(e *Envelope)) {
	r.Route.Actions = append(r.Route.Actions, Action{
		ActionName:          action,
		Callback:            function,
		NeedsAuthentication: true,
		ServiceType:         r.ServiceType,
	})
}

func (route *Route) Handle() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Log route metadata only; SOAP bodies contain device authentication tokens.
		log.Printf("%s %s via %s", aurora.Yellow(r.Method), aurora.Cyan(r.URL.Path), aurora.Cyan(r.Host))
		r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)

		if r.Method != "POST" {
			printError(w, "WiiSOAP can't handle this. Try again later.")
			return
		}

		body, err := ioutil.ReadAll(r.Body)
		if err != nil {
			printError(w, "Error reading request body...")
			return
		}

		// Check if there's a header of the type we need.
		service, actionName := parseAction(r.Header.Get("SOAPAction"))
		if service == "" || actionName == "" {
			service, actionName = sniffActionFromXML(string(body))
		}

		if service == "" || actionName == "" {
			printError(w, "WiiSOAP can't handle this. Try again later.")
			return
		}

		// Verify this is a service type we know.
		switch service {
		case "ecs":
		case "ias":
		case "cas":
			break
		default:
			printError(w, "Unsupported service type...")
			return
		}

		debugPrint("[!] Incoming ", aurora.Yellow(strings.ToUpper(service)), " request - handling request ", aurora.Yellow(actionName))

		// Ensure we can route to this action before processing.
		// Search all registered actions and find a matching action.
		var action Action
		for _, routeAction := range route.Actions {
			if routeAction.ActionName == actionName && routeAction.ServiceType == service {
				action = routeAction
			}
		}

		// Action is only properly populated if we found it previously.
		if action.ActionName == "" && action.ServiceType == "" {
			printError(w, "WiiSOAP can't handle this. Try again later.")
			return
		}

		// Insert the current action being performed.
		e, err := NewEnvelope(service, actionName, body)
		if err != nil {
			printError(w, "Error interpreting request body.")
			return
		}
		e.client = ipBucket(clientIP(r))
		if service == "ias" {
			log.Printf("ias %s fields: %s", actionName, requestFieldShape(e))
			// Registration answers carry account credentials; a console
			// needs a handful per launch, so cap guessing per address.
			if !apiLimiter.allow("ias:"+ipBucket(clientIP(r)), 40, 10*time.Minute) {
				e.Error(7, "too many registration requests; try again later", errors.New("rate limited"))
				w.Header().Set("Content-Type", "text/xml; charset=utf-8")
				_, contents := e.becomeXML()
				w.Write([]byte(contents))
				return
			}
		}

		// Check for authentication.
		if action.NeedsAuthentication {
			success, authErr := checkAuthentication(e)
			// Catch-all in case of invalid formatting or true invalidity.
			if !success || authErr != nil {
				// Report the problem inside a normal SOAP reply. A bare HTTP
				// 401 makes the console show an HTTP-status code (204701)
				// instead of the shop's own error screen.
				code := 901
				if service == "ecs" && actionName == "CheckDeviceStatus" {
					code = authErrorCode(authErr, justRegistered(e.DeviceId()))
					log.Printf("%s login: %s", actionName, authMismatch(e))
				}
				e.Error(code, "authentication failed", authErr)
			} else {
				action.Callback(e)
			}
		} else {
			// Call this action.
			action.Callback(e)
		}

		// Nintendo's services answered with HTTP 200 even when the SOAP body
		// carried an ErrorCode. The console's EC library only maps those codes
		// to the familiar 205xxx screens if it can parse the body, so keep the
		// transport successful and let ErrorCode carry the failure.
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		_, contents := e.becomeXML()
		w.Write([]byte(contents))
	})
}

const (
	RouteVerifyHashedStatement   = `SELECT 1 FROM userbase WHERE device_token_hashed=$1 AND account_id=$2 AND device_id=$3`
	RouteVerifyUnhashedStatement = `SELECT 1 FROM userbase WHERE device_token=$1 AND account_id=$2 AND device_id=$3`
)

// authErrorCode picks the ErrorCode for a refused CheckDeviceStatus, the
// shop's first login. A console whose account this server doesn't know (it
// registered with another shop server) gets 903: the shop's pages answer that
// by registering the console again (needCheckRegistration in
// CheckBalance.html), while 901 is a dead end (205901). 901 stays for a
// console that has just registered and still can't log in, so it never goes
// round in circles, and for database errors, so an outage never makes
// consoles register again.
func authErrorCode(err error, justRegistered bool) int {
	if !justRegistered && (err == nil || errors.Is(err, pgx.ErrNoRows)) {
		return 903
	}
	return 901
}

const reregisterWindow = 5 * time.Minute

func registeredKey(deviceID int) string { return fmt.Sprintf("registered:%d", deviceID) }

// noteRegistered remembers that Register just answered this console.
func noteRegistered(deviceID int) { apiLimiter.allow(registeredKey(deviceID), 5, reregisterWindow) }

func justRegistered(deviceID int) bool {
	return apiLimiter.blocked(registeredKey(deviceID), 1, reregisterWindow)
}

// authMismatch says which part of a refused login doesn't match, for the log;
// never the values themselves.
func authMismatch(e *Envelope) string {
	token, _ := e.getKey("DeviceToken")
	account, _ := e.AccountId()
	kind := "other"
	if len(token) >= 3 && (token[:3] == "WT-" || token[:3] == "ST-") {
		kind = token[:2]
	}
	rows, err := pool.Query(ctx, `SELECT device_token, account_id FROM userbase WHERE device_id=$1`, e.DeviceId())
	if err != nil {
		return "database error"
	}
	defer rows.Close()
	known, tokenOK, accountOK := 0, false, false
	for rows.Next() {
		var stored string
		var acct int64
		if rows.Scan(&stored, &acct) != nil {
			return "database error"
		}
		known++
		tokenOK = tokenOK || syncTokenMatches(token, stored)
		accountOK = accountOK || acct == account
	}
	return fmt.Sprintf("console has %d account(s) here; token %s (%d characters) matches %v, account matches %v", known, kind, len(token), tokenOK, accountOK)
}

// checkAuthentication validates various factors from a given request requiring authentication.
func checkAuthentication(e *Envelope) (bool, error) {
	if ignoreAuth {
		return true, nil
	}

	// Get necessary authentication identifiers.
	deviceToken, err := e.getKey("DeviceToken")
	if err != nil {
		return false, err
	}
	accountId, err := e.AccountId()
	if err != nil {
		return false, err
	}

	hash, tokenType := determineTokenFormat(deviceToken)
	if hash == "" || tokenType == TokenTypeInvalid {
		return false, nil
	}

	var statement string
	if tokenType == TokenTypeHashed {
		statement = RouteVerifyHashedStatement
	} else if tokenType == TokenTypeUnhashed {
		statement = RouteVerifyUnhashedStatement
	}

	// Check using various input given.
	row := pool.QueryRow(ctx, statement, hash, accountId, e.DeviceId())

	var throwaway int
	err = row.Scan(&throwaway)
	if err == pgx.ErrNoRows {
		return false, err
	} else if err != nil {
		// We shouldn't encounter other errors.
		debugPrint("error occurred while checking authentication: ", err)
		return false, err
	} else {
		return true, nil
	}
}

// validateTokenFormat confirms the prefix, size and type of tokens,
// which are expected to be in a format such as
// WT-5d41402abc4b2a76b9719d911017c592 or ST-aech1kae4sheequ8Zohwa.
// It returns an empty string on failure, alongside TokenTypeInvalid.
func determineTokenFormat(token string) (string, TokenType) {
	tokenLen := len(token)
	if tokenLen < 3 {
		return "", TokenTypeInvalid
	}

	switch token[:3] {
	case "ST-":
		// Unhashed tokens are 24 characters in length.
		if tokenLen == 24 {
			return token[3:24], TokenTypeUnhashed
		}
	case "WT-":
		// Hashed tokens are 35 characters in length.
		if tokenLen == 35 {
			return token[3:35], TokenTypeHashed
		}
	}

	return "", TokenTypeInvalid
}

func printError(w http.ResponseWriter, reason string) {
	http.Error(w, reason, http.StatusInternalServerError)
	debugPrint("Failed to handle request: ", aurora.Red(reason))
}

// requestFieldShape lists a request's field names with the length of each
// value, never the values: IAS requests carry the serial number and tokens.
// It shows which fields a console really sends (such as a device certificate).
func requestFieldShape(e *Envelope) string {
	var b strings.Builder
	if e.doc == nil {
		return ""
	}
	for n := e.doc.FirstChild; n != nil; n = n.NextSibling {
		if n.Type != xmlquery.ElementNode {
			continue
		}
		fmt.Fprintf(&b, "%s(%d) ", n.Data, len(strings.TrimSpace(n.InnerText())))
	}
	return strings.TrimSpace(b.String())
}
