#include <Foundation/Foundation.h>
#include <MacTypes.h>
#include <Security/SecBase.h>
#include <Security/SecItem.h>
#include <Security/Security.h>

OSStatus getIdentityReference(NSString *label, NSData *serialNumber, NSData *subjectKeyId,
                              int useDataProtectionKeychain, SecIdentityRef *result) {
  // Get a certificate
  NSMutableDictionary *query = [[NSMutableDictionary alloc] init];
  query[(id)kSecClass] = (id)kSecClassCertificate;
  query[(id)kSecAttrLabel] = label;
  query[(id)kSecReturnRef] = (id)kCFBooleanTrue;

  // Optional parameters
  if (useDataProtectionKeychain) {
    query[(id)kSecUseDataProtectionKeychain] = @YES;
  }
  if (serialNumber) {
    query[(id)kSecAttrSerialNumber] = serialNumber;
  }
  if (subjectKeyId) {
    query[(id)kSecAttrSubjectKeyID] = subjectKeyId;
  }

  CFTypeRef certRef = NULL;
  OSStatus status = SecItemCopyMatching((__bridge CFDictionaryRef)query, &certRef);
  if (status != errSecSuccess) {
    return status;
  }

  // Creating an identity for the certificate
  status = SecIdentityCreateWithCertificate(NULL, (SecCertificateRef)certRef, result);
  CFRelease(certRef);
  if (status != errSecSuccess) {
    return status;
  }

  return 0;
}

OSStatus getIdentityPersistentReference(NSString *label, NSData *serialNumber, NSData *subjectKeyId,
                                        int useDataProtectionKeychain, CFDataRef *result) {
  SecIdentityRef identityRef = NULL;
  OSStatus status = getIdentityReference(label, serialNumber, subjectKeyId, useDataProtectionKeychain, &identityRef);
  if (status != errSecSuccess) {
    return status;
  }

  // Creating identity persistent reference
  NSMutableDictionary *query = [[NSMutableDictionary alloc] init];
  query[(id)kSecValueRef] = (__bridge id)identityRef;
  query[(id)kSecReturnPersistentRef] = @YES;
  if (useDataProtectionKeychain) {
    query[(id)kSecUseDataProtectionKeychain] = @YES;
  }

  status = SecItemCopyMatching((__bridge CFDictionaryRef)query, (CFTypeRef *)result);
  CFRelease(identityRef);
  if (status != errSecSuccess) {
    return status;
  }

  return 0;
}

OSStatus setPreferredIdentity(CFStringRef name, SecIdentityRef identityRef) {
  CFArrayRef keyUsage = CFArrayCreate(NULL,
                                      (const void *[]){kSecAttrCanEncrypt, kSecAttrCanDecrypt, kSecAttrCanSign,
                                                       kSecAttrCanVerify, kSecAttrCanWrap, kSecAttrCanUnwrap},
                                      6, &kCFTypeArrayCallBacks);

  // Set preferred identity
  OSStatus identitySetStatus = SecIdentitySetPreferred(identityRef, name, keyUsage);
  CFRelease(keyUsage);
  return identitySetStatus;
}
