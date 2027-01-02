package templates

import "time"

// NameDeviceChange is the e-mail about a change that was confirmed on a phone (D-198).
const NameDeviceChange = "device_change"

var _ = func() []string {
	names = append(names, NameDeviceChange)
	return nil
}()

// deviceChanges says what an audited action was, by language. Only what somebody would want to hear about when it was not them.
var deviceChanges = map[string]map[string]string{
	"api_key.create":                 {English: "An API key was created.", Turkish: "Bir API anahtarı oluşturuldu."},
	"license_key.create":             {English: "A license key was created.", Turkish: "Bir lisans anahtarı oluşturuldu."},
	"invitation.create":              {English: "Somebody was invited.", Turkish: "Birine davet gönderildi."},
	"invitation.resend":              {English: "A new invitation link was made.", Turkish: "Yeni bir davet bağlantısı oluşturuldu."},
	"member.role_change":             {English: "The role of a member was changed.", Turkish: "Bir üyenin rolü değiştirildi."},
	"member.remove":                  {English: "A member was removed.", Turkish: "Bir üye çıkarıldı."},
	"member.two_factor_reset":        {English: "The two-factor sign-in of a member was reset.", Turkish: "Bir üyenin iki adımlı girişi sıfırlandı."},
	"org.two_factor_requirement":     {English: "The requirement of two-factor sign-in was changed.", Turkish: "İki adımlı giriş zorunluluğu değiştirildi."},
	"user.password_change":           {English: "Your password was changed.", Turkish: "Parolanız değiştirildi."},
	"user.two_factor_enable":         {English: "Two-factor sign-in was turned on.", Turkish: "İki adımlı giriş açıldı."},
	"user.two_factor_disable":        {English: "Two-factor sign-in was turned off.", Turkish: "İki adımlı giriş kapatıldı."},
	"user.recovery_codes_renew":      {English: "New recovery codes were made; the old ones no longer work.", Turkish: "Yeni kurtarma kodları oluşturuldu; eskileri artık çalışmaz."},
	"sso.connection.create":          {English: "A single sign-on connection was added.", Turkish: "Bir tek oturum açma bağlantısı eklendi."},
	"sso.connection.update":          {English: "A single sign-on connection was changed.", Turkish: "Bir tek oturum açma bağlantısı değiştirildi."},
	"sso.connection.metadata_accept": {English: "New metadata of an identity provider was accepted.", Turkish: "Bir kimlik sağlayıcının yeni metadata'sı kabul edildi."},
	"sso.enforcement.update":         {English: "The requirement of single sign-on was changed.", Turkish: "Tek oturum açma zorunluluğu değiştirildi."},
	"sso.role_mappings.update":       {English: "The roles given by single sign-on groups were changed.", Turkish: "Tek oturum açma gruplarının verdiği roller değiştirildi."},
	"scim.token.create":              {English: "A SCIM token was created.", Turkish: "Bir SCIM token'ı oluşturuldu."},
}

// DeviceChangeData is a change that was made on a phone.
type DeviceChangeData struct {
	Change  string // set by DeviceChange
	Device  string
	OrgName string // "" for the account itself
	IP      string
	At      time.Time
	Link    string
}

// DeviceChange renders the e-mail about action, an action of the audit log; false for one that nobody is told about.
func DeviceChange(locale, action string, d DeviceChangeData) (Message, bool) {
	what, ok := deviceChanges[action]
	if !ok {
		return Message{}, false
	}
	d.Change = what[Normalize(locale)]
	return must(Render(NameDeviceChange, locale, d)), true
}
