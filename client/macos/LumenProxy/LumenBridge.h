#import <Foundation/Foundation.h>
NS_ASSUME_NONNULL_BEGIN
@interface LumenBridge : NSObject
- (NSError *)startFromYAML:(NSString *)yaml;
- (void)stop;
- (BOOL)isRunning;
- (void)selectProxy:(NSString *)group proxy:(NSString *)proxy;
- (NSString *)getStatsJSON;
- (NSString *)version;
@end
LumenBridge *LumenNewBridge(void);
NS_ASSUME_NONNULL_END
