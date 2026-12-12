// Package transfer moves a whole suite installation to another one: it gathers every app's export, the people of
// Keycloak and the dashboard's own data into one package, encrypts it with a passphrase, and later feeds it to the
// apps and Keycloak of an empty installation.
//
// The package is open: one JSON document, compressed with gzip and encrypted with age (https://age-encryption.org)
// to a passphrase, so it can also be opened without the suite:
//
//	age -d jsp-it-business-suite-2026-12-08.json.gz.age | gunzip > export.json
package transfer

import (
	"bufio"
	"compress/gzip"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"filippo.io/age"
)

// The package's format.
const (
	Format        = "jsp-it-business-suite-export"
	FormatVersion = 1
)

// MinPassphrase is the shortest passphrase accepted, in characters.
const MinPassphrase = 12

// WorkFactor is the scrypt work factor (log2 N) of new packages: age's default, which takes about a second and
// 256 MiB of memory. Tests lower it.
var WorkFactor = 18

// maxWorkFactor bounds the work a file to be opened may ask for, so a crafted file cannot tie the server up.
const maxWorkFactor = 18

// MaxPlain bounds the size of an opened package's JSON document.
const MaxPlain = 2 << 30

// Package is the whole export.
type Package struct {
	Format        string                     `json:"format"`
	FormatVersion int                        `json:"formatVersion"`
	ExportID      string                     `json:"exportId"`
	ExportedAt    time.Time                  `json:"exportedAt"`
	SuiteVersion  string                     `json:"suiteVersion"`
	Source        Source                     `json:"source"`
	Keycloak      Keycloak                   `json:"keycloak"`
	Portal        Portal                     `json:"portal"`
	Apps          map[string]json.RawMessage `json:"apps"`
	Counts        map[string]map[string]int  `json:"counts"`
}

// Source tells where the package came from: the public base URLs of the dashboard and of each app, by app id (the
// app's Keycloak client id, such as contract-reminder).
type Source struct {
	PortalURL string            `json:"portalUrl"`
	Apps      map[string]string `json:"apps"`
}

// Keycloak holds the realm's people.
type Keycloak struct {
	Realm string `json:"realm"`
	Users []User `json:"users"`
}

// User is one person of the realm, without credentials or ids.
type User struct {
	Username      string              `json:"username"`
	Email         string              `json:"email"`
	FirstName     string              `json:"firstName"`
	LastName      string              `json:"lastName"`
	Enabled       bool                `json:"enabled"`
	EmailVerified bool                `json:"emailVerified"`
	Attributes    map[string][]string `json:"attributes,omitempty"`
	Groups        []string            `json:"groups"`
	RealmRoles    []string            `json:"realmRoles"`
	ClientRoles   map[string][]string `json:"clientRoles"`
}

// Portal is the dashboard's own data. Calendar subscription addresses are secrets and are not exported.
type Portal struct {
	Layouts []Layout `json:"layouts"`
	// DefaultLayout is the suite-wide default layout an administrator saved, if any.
	DefaultLayout json.RawMessage `json:"defaultLayout,omitempty"`
	// AppSet is the id of the organisation's industry app set, if one was chosen ("all" when the first-run step was
	// skipped). Packages of suite 0.6 and earlier have none.
	AppSet string `json:"appSet,omitempty"`
	// Messages are the administrators' messages, with the people who dismissed each. Packages of suite versions
	// before messages have none.
	Messages []Message `json:"messages,omitempty"`
	// Notifications are each person's notification settings and read and dismissed marks. The notifications
	// themselves are not exported: the apps make them again from their own data.
	Notifications []NotificationPerson `json:"notifications,omitempty"`
}

// Message is an administrators' message under the dashboard's top bar and in the apps' suite bars.
type Message struct {
	// Severity is info or warning.
	Severity string `json:"severity"`
	// Text is the message by language: fi and en.
	Text      map[string]string `json:"text"`
	Link      string            `json:"link,omitempty"`
	Starts    time.Time         `json:"starts"`
	Ends      time.Time         `json:"ends"`
	CreatedBy string            `json:"createdBy,omitempty"`
	CreatedAt time.Time         `json:"createdAt"`
	// DismissedBy are the email addresses of the people who dismissed the message.
	DismissedBy []string `json:"dismissedBy,omitempty"`
}

// NotificationPerson is one person's notification data, by their email address.
type NotificationPerson struct {
	Email string `json:"email"`
	// Settings are the apps and kinds the person turned off: {"appsOff": [...], "kindsOff": {"app": [...]}}, with
	// the dashboard's app ids.
	Settings json.RawMessage    `json:"settings,omitempty"`
	Marks    []NotificationMark `json:"marks,omitempty"`
}

// NotificationMark tells that a person read or dismissed one notification of an app (by the dashboard's app id).
type NotificationMark struct {
	App  string    `json:"app"`
	ID   string    `json:"id"`
	Time time.Time `json:"time"`
	// Read and Dismissed are when; a dismissed notification is also read.
	Read      time.Time  `json:"read"`
	Dismissed *time.Time `json:"dismissed,omitempty"`
}

// Layout is one person's dashboard layout, by their email address.
type Layout struct {
	Email  string          `json:"email"`
	Layout json.RawMessage `json:"layout"`
}

// Errors of Open.
var (
	ErrPassphrase = errors.New("the passphrase does not open the file")
	ErrNotExport  = errors.New("the file is not a suite export")
	ErrNewer      = errors.New("the file is from a newer version of the suite")
	ErrTooLarge   = errors.New("the file is too large")
)

// NewExportID returns a random UUID (version 4).
func NewExportID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err) // crypto/rand does not fail on supported platforms
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// CheckPassphrase tells whether a passphrase is long enough.
func CheckPassphrase(p string) bool { return utf8.RuneCountInString(p) >= MinPassphrase }

// Seal writes the package to w: JSON, compressed with gzip and encrypted with age to the passphrase.
func Seal(w io.Writer, passphrase string, p *Package) error {
	r, err := age.NewScryptRecipient(passphrase)
	if err != nil {
		return err
	}
	r.SetWorkFactor(WorkFactor)
	bw := bufio.NewWriterSize(w, 64<<10)
	enc, err := age.Encrypt(bw, r)
	if err != nil {
		return err
	}
	zw := gzip.NewWriter(enc)
	if err := json.NewEncoder(zw).Encode(p); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	if err := enc.Close(); err != nil {
		return err
	}
	return bw.Flush()
}

// Open decrypts, decompresses and reads a package. It tells a wrong passphrase (ErrPassphrase), a file that is not
// an export (ErrNotExport) and a newer format (ErrNewer) apart.
func Open(r io.Reader, passphrase string) (*Package, error) {
	if passphrase == "" {
		return nil, ErrPassphrase
	}
	id, err := age.NewScryptIdentity(passphrase)
	if err != nil {
		return nil, ErrPassphrase
	}
	id.SetMaxWorkFactor(max(maxWorkFactor, WorkFactor))
	plain, err := age.Decrypt(r, id)
	if err != nil {
		var nm *age.NoIdentityMatchError
		if errors.As(err, &nm) && len(nm.StanzaTypes) == 1 && nm.StanzaTypes[0] == "scrypt" {
			return nil, ErrPassphrase
		}
		return nil, fmt.Errorf("%w: %v", ErrNotExport, err)
	}
	zr, err := gzip.NewReader(plain)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNotExport, err)
	}
	lr := &io.LimitedReader{R: zr, N: MaxPlain + 1}
	var p Package
	dec := json.NewDecoder(lr)
	if err := dec.Decode(&p); err != nil {
		if lr.N <= 0 {
			return nil, ErrTooLarge
		}
		return nil, fmt.Errorf("%w: %v", ErrNotExport, err)
	}
	if p.Format != Format {
		return nil, fmt.Errorf("%w: format %q", ErrNotExport, p.Format)
	}
	if p.FormatVersion > FormatVersion {
		return nil, fmt.Errorf("%w: format version %d", ErrNewer, p.FormatVersion)
	}
	if p.FormatVersion < 1 || p.ExportID == "" || len(p.ExportID) > 100 || strings.ContainsAny(p.ExportID, "\r\n") {
		return nil, fmt.Errorf("%w: format version %d, export id %q", ErrNotExport, p.FormatVersion, p.ExportID)
	}
	for id, doc := range p.Apps {
		if len(doc) == 0 || doc[0] != '{' {
			return nil, fmt.Errorf("%w: the document of %s is not an object", ErrNotExport, id)
		}
	}
	return &p, nil
}
