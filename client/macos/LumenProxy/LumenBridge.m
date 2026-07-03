#import "LumenBridge.h"
@implementation LumenBridge
- (NSError *)startFromYAML:(NSString *)yaml { NSLog(@"Lumen: start (stub)"); return nil; }
- (void)stop { NSLog(@"Lumen: stop (stub)"); }
- (BOOL)isRunning { return NO; }
- (void)selectProxy:(NSString *)group proxy:(NSString *)proxy {}
- (NSString *)getStatsJSON { return @"{\"upload\":0,\"download\":0,\"connects\":0}"; }
- (NSString *)version { return @"0.1.0"; }
@end
LumenBridge *LumenNewBridge(void) { return [[LumenBridge alloc] init]; }
