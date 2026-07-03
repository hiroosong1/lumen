// LumenBridge.h
// gomobile bind 生成的 Objective-C 框架头文件
// 实际开发时通过 `gomobile bind -target=ios` 生成

#import <Foundation/Foundation.h>

NS_ASSUME_NONNULL_BEGIN

// Go 内核绑定的 Bridge 类
@interface LumenBridge : NSObject

// 从 YAML 配置启动代理
- (NSError *)startFromYAML:(NSString *)yaml;
// 停止代理
- (void)stop;
// 是否运行中
- (BOOL)isRunning;
// 切换代理节点
- (void)selectProxy:(NSString *)group proxy:(NSString *)proxy;
// 获取统计 JSON
- (NSString *)getStatsJSON;
// 版本号
- (NSString *)version;

@end

// 工厂函数
LumenBridge *LumenNewBridge(void);

NS_ASSUME_NONNULL_END
