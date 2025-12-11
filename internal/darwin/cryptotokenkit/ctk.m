#import "ctk.h"
#import <CommonCrypto/CommonDigest.h>
#import <CryptoTokenKit/CryptoTokenKit.h>
#import <Foundation/Foundation.h>
#import <Security/Security.h>

SecCertificateRef GetCertificateRef(NSString *label) {
  NSMutableDictionary *query = [[NSMutableDictionary alloc] init];

  [query setObject:(id)kSecClassCertificate forKey:(id)kSecClass];
  [query setObject:(id)kCFBooleanTrue forKey:(id)kSecReturnRef];
  [query setObject:label forKey:(id)kSecAttrLabel];
  [query setObject:(id)kCFBooleanTrue forKey:(id)kSecUseDataProtectionKeychain];
  [query setObject:(id)kSecMatchLimitOne forKey:(id)kSecMatchItemList];

  SecCertificateRef certificateRef;
  OSStatus resultCode = SecItemCopyMatching((CFDictionaryRef)query, (CFTypeRef *)&certificateRef);
  if (errSecSuccess == resultCode) {
    return certificateRef;
  } else {
    NSLog(@"SecItemCopyMatching failed for %@: %d", label, resultCode);
    return nil;
  }
}
