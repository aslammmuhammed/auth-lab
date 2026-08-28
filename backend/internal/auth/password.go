// Package auth holds credential primitives that don't belong to any one layer:
// password hashing and JWT creation/verification. It imports no other internal
// package, so both the service and the middleware can depend on it freely.
package auth

import "golang.org/x/crypto/bcrypt"

// HashPassword turns a plaintext password into a bcrypt hash. bcrypt bakes in a
// random salt and a cost factor, so identical passwords produce different
// hashes and brute-forcing is deliberately slow. We store ONLY this string.
func HashPassword(plain string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// CheckPassword reports whether plain matches the stored hash. bcrypt extracts
// the salt+cost from the hash itself, re-hashes plain, and compares in constant
// time. We never "decrypt" — hashing is one-way by design.
func CheckPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
