// LumenBridge.m
// 在 gomobile bind 生成 LumenCore.framework 之前，提供一个 stub 实现
// 生成后替换为 #import <LumenCore/LumenCore.h>
#import "LumenBridge.h"

@implementation LumenBridge

- (NSError *)startFromYAML:(NSString *)yaml {
    // stub 实现 — gomobile bind 生成后替换
    NSLog(@"Lumen: startFromYAML (stub)");
    return nil;
}

- (void)stop {
    NSLog(@"Lumen: stop (stub)");
}

- (BOOL)isRunning {
    return NO;
}

- (void)selectProxy:(NSString *)group proxy:(NSString *)proxy {
    NSLog(@"Lumen: selectProxy %@ -> %@ (stub)", group, proxy);
}

- (NSString *)getStatsJSON {
    return @"{\"upload\":0,\"download\":0,\"connects\":0}";
}

- (NSString *)version {
    return @"0.1.0";
}

@end

LumenBridge *LumenNewBridge(void) {
    return [[LumenBridge alloc] init];
}
