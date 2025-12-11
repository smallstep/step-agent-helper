#import <Security/Security.h>

// getIdentityReference returns a reference for a given identity.
OSStatus getIdentityReference(NSString *label, NSData *serialNumber, NSData *subjectKeyId, int useDataProtectionKeychain, SecIdentityRef *result);

// getIdentityPersistentReference returns a persistent reference for a given identity.
OSStatus getIdentityPersistentReference(NSString *label, NSData *serialNumber, NSData *subjectKeyId, int useDataProtectionKeychain, CFDataRef *result);

// setPreferredIdentity sets the identity.
OSStatus setPreferredIdentity(CFStringRef name, SecIdentityRef identityRef);
