package main

// Bản quyền QuangDev Ôn Thi 10 (v0.1), theo mẫu QuangDev Lab/Sớ nhưng dùng
// cặp khóa Ed25519 riêng của QuangDev Ôn Thi 10 (assets/public_key.txt ghim
// trong exe, khóa riêng mã hóa trong assets/admin_key.enc.json, mở bằng
// mật khẩu quản trị lúc tạo key).
//
// v0.1 dùng cặp khóa DEV + mật khẩu quản trị mặc định theo quy ước năm
// viết phần mềm. Trước khi bán PHẢI tạo khóa chính thức bằng mật khẩu
// thật của Phùng (go run ./cmd/keysetup -label PRODUCTION) rồi build
// lại; key DEV sẽ hết hiệu lực.
//
// Hết hạn/ân hạn qua: khóa tính năng quản lý (khách hàng/doanh thu,
// trợ lý AI sinh câu, sửa gói giá) nhưng vẫn xem kiến thức và làm bài
// cơ bản bình thường — không khóa việc học của học sinh.

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

//go:embed assets/public_key.txt
var publicKeyHex string

//go:embed assets/admin_key.enc.json
var adminKeyEncJSON []byte

func pinnedPublicKey() ed25519.PublicKey {
	b, err := hex.DecodeString(strings.TrimSpace(publicKeyHex))
	if err != nil || len(b) != ed25519.PublicKeySize {
		return nil
	}
	return ed25519.PublicKey(b)
}

// keyLabel đọc nhãn khóa (DEV/PRODUCTION) trong file khóa mã hóa.
func keyLabel() string {
	var ek encryptedKey
	if err := json.Unmarshal(adminKeyEncJSON, &ek); err != nil || ek.Label == "" {
		return "DEV"
	}
	return ek.Label
}

// ---- Gói bản quyền ----

type LicensePlan struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Months   int    `json:"months"` // 0 = vĩnh viễn
	PriceVND int64  `json:"price_vnd"`
}

// Giá mặc định là GIÁ GỢI Ý (cùng khung QuangDev Lab/Sớ), sửa được
// trong mục Bản quyền; chờ Phùng chốt giá bán chính thức trước khi bán.
var defaultLicensePlans = []LicensePlan{
	{ID: "3m", Name: "3 tháng", Months: 3, PriceVND: 79000},
	{ID: "6m", Name: "6 tháng", Months: 6, PriceVND: 129000},
	{ID: "1y", Name: "12 tháng", Months: 12, PriceVND: 199000},
	{ID: "lifetime", Name: "Vĩnh viễn (gồm cập nhật phiên bản mới)", Months: 0, PriceVND: 499000},
}

func (s *Store) licensePlans() []LicensePlan {
	if len(s.LicensePlans) == 0 {
		return defaultLicensePlans
	}
	return s.LicensePlans
}

func (s *Store) planByID(id string) (LicensePlan, bool) {
	for _, p := range s.licensePlans() {
		if p.ID == id {
			return p, true
		}
	}
	return LicensePlan{}, false
}

const (
	trialDays = 30
	graceDays = 5
)

// Thông tin liên hệ mua bản quyền mặc định (Phùng đã cung cấp cho
// QuangDev Lab), sửa được trong mục Bản quyền.
var defaultPurchaseInfo = map[string]string{
	"seller": "QuangDev",
	"zalo":   "0886783572",
	"email":  "quang8@gmail.com",
	"bank":   "NGUYEN QUANG HOA — BIDV 8889199866",
}

func (s *Store) purchaseInfo() map[string]string {
	if len(s.PurchaseInfo) == 0 {
		return defaultPurchaseInfo
	}
	return s.PurchaseInfo
}

// ---- Key bản quyền ----

type License struct {
	Version    int    `json:"v"`
	Product    string `json:"product"`
	ID         string `json:"id"`
	Customer   string `json:"customer"`
	Plan       string `json:"plan"`
	MachineID  string `json:"machine_id"`
	IssuedAt   int64  `json:"issued_at"`
	ExpiresAt  int64  `json:"expires_at"` // 0 = vĩnh viễn
	TransferOf string `json:"transfer_of,omitempty"`
}

func newLicenseID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "QDOT-" + strings.ToUpper(hex.EncodeToString(b))
}

// signLicense trả về "QDOT1.<payload>.<chữ ký>" (base64url).
func signLicense(priv ed25519.PrivateKey, lic License) (string, error) {
	payload, err := json.Marshal(lic)
	if err != nil {
		return "", err
	}
	sig := ed25519.Sign(priv, payload)
	enc := base64.RawURLEncoding
	return "QDOT1." + enc.EncodeToString(payload) + "." + enc.EncodeToString(sig), nil
}

// parseLicense nhận chuỗi key hoặc nội dung file bản quyền JSON
// dạng {"key":"QDOT1...."} (file khách tải/giữ, quét QR cũng ra chuỗi).
func parseLicense(pub ed25519.PublicKey, key string) (License, error) {
	var lic License
	key = strings.TrimSpace(key)
	if strings.HasPrefix(key, "{") {
		var wrap struct {
			Key string `json:"key"`
		}
		if err := json.Unmarshal([]byte(key), &wrap); err == nil && wrap.Key != "" {
			key = strings.TrimSpace(wrap.Key)
		}
	}
	parts := strings.Split(key, ".")
	if len(parts) != 3 || parts[0] != "QDOT1" {
		return lic, errors.New("key không đúng định dạng QuangDev Ôn Thi 10")
	}
	enc := base64.RawURLEncoding
	payload, err := enc.DecodeString(parts[1])
	if err != nil {
		return lic, errors.New("key bị hỏng (phần dữ liệu)")
	}
	sig, err := enc.DecodeString(parts[2])
	if err != nil {
		return lic, errors.New("key bị hỏng (phần chữ ký)")
	}
	if len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, payload, sig) {
		return lic, errors.New("chữ ký key không hợp lệ")
	}
	if err := json.Unmarshal(payload, &lic); err != nil {
		return lic, errors.New("nội dung key không đọc được")
	}
	if lic.Version != 1 || lic.Product != "quangdev-on-thi-10" {
		return lic, errors.New("key không phải của QuangDev Ôn Thi 10 hoặc phiên bản chưa hỗ trợ")
	}
	return lic, nil
}

// ---- Trạng thái bản quyền ----

type LicenseState string

const (
	stateTrial        LicenseState = "trial"
	stateActive       LicenseState = "active"
	stateGrace        LicenseState = "grace"
	stateLocked       LicenseState = "locked"
	stateRevoked      LicenseState = "revoked"
	stateWrongMachine LicenseState = "wrong-machine"
)

type LicenseStatus struct {
	State       LicenseState `json:"state"`
	Plan        string       `json:"plan,omitempty"`
	PlanName    string       `json:"plan_name,omitempty"`
	Customer    string       `json:"customer,omitempty"`
	LicenseID   string       `json:"license_id,omitempty"`
	MachineID   string       `json:"machine_id"`
	ExpiresAt   int64        `json:"expires_at,omitempty"`
	GraceEndsAt int64        `json:"grace_ends_at,omitempty"`
	DaysLeft    int          `json:"days_left"`
	CanManage   bool         `json:"can_manage"` // còn dùng tính năng quản lý
	KeyLabel    string       `json:"key_label"`  // DEV | PRODUCTION
	Message     string       `json:"message"`
}

// evaluateLicense tính trạng thái tại now. lic == nil: dùng thử từ
// trialStart. Hàm thuần để test.
func evaluateLicense(now, trialStart time.Time, lic *License, machine string, revoked map[string]bool, plans []LicensePlan) LicenseStatus {
	base := LicenseStatus{MachineID: machine, KeyLabel: keyLabel()}
	if lic != nil {
		base.Plan, base.Customer, base.LicenseID, base.ExpiresAt = lic.Plan, lic.Customer, lic.ID, lic.ExpiresAt
		for _, p := range plans {
			if p.ID == lic.Plan {
				base.PlanName = p.Name
			}
		}
		if revoked[lic.ID] {
			base.State = stateRevoked
			base.Message = "Key đã bị thu hồi. Tính năng quản lý tạm khóa; vẫn xem kiến thức và làm bài cơ bản được. Liên hệ QuangDev để được hỗ trợ."
			return base
		}
		if lic.MachineID != machine {
			base.State = stateWrongMachine
			base.Message = "Key này gắn với một máy tính khác (key gắn một máy). Tính năng quản lý tạm khóa; vẫn xem kiến thức và làm bài cơ bản được."
			return base
		}
		if lic.ExpiresAt == 0 {
			base.State = stateActive
			base.DaysLeft = -1
			base.CanManage = true
			base.Message = "Bản quyền vĩnh viễn đang hoạt động."
			return base
		}
		return expiryStatus(now, time.Unix(lic.ExpiresAt, 0), base, false)
	}
	exp := trialStart.AddDate(0, 0, trialDays)
	base.Plan = "trial"
	base.PlanName = "Dùng thử 30 ngày (đầy đủ tính năng)"
	base.ExpiresAt = exp.Unix()
	return expiryStatus(now, exp, base, true)
}

func expiryStatus(now, exp time.Time, base LicenseStatus, isTrial bool) LicenseStatus {
	graceEnd := exp.AddDate(0, 0, graceDays)
	base.GraceEndsAt = graceEnd.Unix()
	switch {
	case now.Before(exp):
		if isTrial {
			base.State = stateTrial
		} else {
			base.State = stateActive
		}
		base.CanManage = true
		base.DaysLeft = int(exp.Sub(now).Hours() / 24)
		if isTrial {
			base.Message = fmt.Sprintf("Đang dùng thử đầy đủ tính năng, còn %d ngày.", base.DaysLeft)
		} else {
			base.Message = "Bản quyền đang hoạt động."
		}
	case now.Before(graceEnd):
		base.State = stateGrace
		base.CanManage = true
		base.DaysLeft = int(graceEnd.Sub(now).Hours() / 24)
		base.Message = "Đã hết hạn, đang trong 5 ngày ân hạn — vui lòng mua/gia hạn bản quyền. Hết ân hạn sẽ khóa tính năng quản lý (vẫn xem kiến thức và làm bài cơ bản được)."
	default:
		base.State = stateLocked
		base.DaysLeft = 0
		base.Message = "Đã hết hạn và qua thời gian ân hạn: tính năng quản lý tạm khóa, vẫn xem kiến thức và làm bài cơ bản được. Kích hoạt key mới để mở lại quản lý ngay."
	}
	return base
}

// licenseStatus đọc trạng thái từ store tại now.
func (a *App) licenseStatus(now time.Time) LicenseStatus {
	revoked := map[string]bool{}
	for _, id := range a.store.RevokedIDs {
		revoked[id] = true
	}
	var lic *License
	if strings.TrimSpace(a.store.LicenseKey) != "" {
		if l, err := parseLicense(pinnedPublicKey(), a.store.LicenseKey); err == nil {
			lic = &l
		}
	}
	trialStart := time.Unix(a.store.TrialStart, 0)
	if a.store.TrialStart == 0 {
		trialStart = now
	}
	return evaluateLicense(now, trialStart, lic, machineID(), revoked, a.store.licensePlans())
}

// ---- Danh sách thu hồi ký số ----

type RevocationList struct {
	Version    int      `json:"v"`
	Product    string   `json:"product"`
	IssuedAt   int64    `json:"issued_at"`
	RevokedIDs []string `json:"revoked_ids"`
}

type SignedRevocation struct {
	List      RevocationList `json:"list"`
	Signature string         `json:"signature"`
}

func signRevocation(priv ed25519.PrivateKey, rl RevocationList) (SignedRevocation, error) {
	b, err := json.Marshal(rl)
	if err != nil {
		return SignedRevocation{}, err
	}
	return SignedRevocation{List: rl, Signature: base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv, b))}, nil
}

func verifyRevocation(pub ed25519.PublicKey, sr SignedRevocation) error {
	if sr.List.Product != "quangdev-on-thi-10" {
		return errors.New("danh sách thu hồi không phải của QuangDev Ôn Thi 10")
	}
	b, err := json.Marshal(sr.List)
	if err != nil {
		return err
	}
	sig, err := base64.RawURLEncoding.DecodeString(sr.Signature)
	if err != nil {
		return errors.New("danh sách thu hồi bị hỏng")
	}
	if len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, b, sig) {
		return errors.New("chữ ký danh sách thu hồi không hợp lệ")
	}
	return nil
}

// applyRevocation gộp danh sách thu hồi đã xác minh (chỉ nhận bản mới hơn).
func (a *App) applyRevocation(sr SignedRevocation) (added int, err error) {
	if err := verifyRevocation(pinnedPublicKey(), sr); err != nil {
		return 0, err
	}
	if sr.List.IssuedAt < a.store.RevocationIssuedAt {
		return 0, errors.New("danh sách thu hồi này cũ hơn bản máy đã có, không nạp")
	}
	seen := map[string]bool{}
	for _, id := range a.store.RevokedIDs {
		seen[id] = true
	}
	for _, id := range sr.List.RevokedIDs {
		if !seen[id] {
			a.store.RevokedIDs = append(a.store.RevokedIDs, id)
			seen[id] = true
			added++
		}
	}
	a.store.RevocationIssuedAt = sr.List.IssuedAt
	return added, nil
}

// ---- Mã hóa khóa riêng bằng mật khẩu quản trị (PBKDF2 + AES-256-GCM) ----

func pbkdf2SHA256(password, salt []byte, iter, keyLen int) []byte {
	hLen := 32
	numBlocks := (keyLen + hLen - 1) / hLen
	var dk []byte
	for block := 1; block <= numBlocks; block++ {
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		mac.Write([]byte{byte(block >> 24), byte(block >> 16), byte(block >> 8), byte(block)})
		u := mac.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)
		for i := 1; i < iter; i++ {
			mac = hmac.New(sha256.New, password)
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

const pbkdf2Iterations = 210000

type encryptedKey struct {
	Version    int    `json:"v"`
	Label      string `json:"label"`
	Salt       string `json:"salt"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
	Iterations int    `json:"iterations"`
}

func encryptPrivateKey(priv ed25519.PrivateKey, password, label string) (encryptedKey, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return encryptedKey{}, err
	}
	key := pbkdf2SHA256([]byte(password), salt, pbkdf2Iterations, 32)
	block, err := aes.NewCipher(key)
	if err != nil {
		return encryptedKey{}, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return encryptedKey{}, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return encryptedKey{}, err
	}
	ct := gcm.Seal(nil, nonce, []byte(priv), nil)
	return encryptedKey{
		Version: 1, Label: label,
		Salt:       base64.StdEncoding.EncodeToString(salt),
		Nonce:      base64.StdEncoding.EncodeToString(nonce),
		Ciphertext: base64.StdEncoding.EncodeToString(ct),
		Iterations: pbkdf2Iterations,
	}, nil
}

func decryptPrivateKey(ek encryptedKey, password string) (ed25519.PrivateKey, error) {
	salt, err := base64.StdEncoding.DecodeString(ek.Salt)
	if err != nil {
		return nil, err
	}
	nonce, err := base64.StdEncoding.DecodeString(ek.Nonce)
	if err != nil {
		return nil, err
	}
	ct, err := base64.StdEncoding.DecodeString(ek.Ciphertext)
	if err != nil {
		return nil, err
	}
	iter := ek.Iterations
	if iter <= 0 {
		iter = pbkdf2Iterations
	}
	key := pbkdf2SHA256([]byte(password), salt, iter, 32)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	pt, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return nil, errors.New("mật khẩu quản trị không đúng")
	}
	if len(pt) != ed25519.PrivateKeySize {
		return nil, errors.New("khóa ký không hợp lệ")
	}
	return ed25519.PrivateKey(pt), nil
}

// unlockAdminKey mở khóa riêng nhúng trong exe bằng mật khẩu quản trị
// (bản DEV: mật khẩu mặc định theo quy ước năm viết phần mềm).
func unlockAdminKey(password string) (ed25519.PrivateKey, string, error) {
	var ek encryptedKey
	if err := json.Unmarshal(adminKeyEncJSON, &ek); err != nil {
		return nil, "", err
	}
	priv, err := decryptPrivateKey(ek, password)
	return priv, ek.Label, err
}
