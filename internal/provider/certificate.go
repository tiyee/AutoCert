package provider

import "time"

type Certificate struct {
	CertUrl           string `json:"certUrl"`
	CertStableUrl     string `json:"certStableUrl"`
	PrivateKey        string `json:"privateKey"`
	Certificate       string `json:"certificate"`
	IssuerCertificate string `json:"issuerCertificate"`
	Csr               string `json:"csr"`
}

type CertStat struct {
	LastTime    int64  `json:"last_time"`
	Fingerprint string `json:"fingerprint"`
	CertName    string `json:"cert_name"`
	CertId      string `json:"cert_id"`
}

func (s CertStat) Renewable() bool {
	return s.renewableAt(time.Now())
}

func (s CertStat) renewableAt(now time.Time) bool {
	return s.LastTime <= now.Add(10*24*time.Hour).Unix()
}
func LatestCertificate(certs []CertStat) (CertStat, bool) {
	if len(certs) == 0 {
		return CertStat{}, false
	}
	latest := certs[0]
	for _, cert := range certs[1:] {
		if cert.LastTime > latest.LastTime {
			latest = cert
		}
	}
	return latest, true
}
