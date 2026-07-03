using System;
using System.Runtime.InteropServices;

namespace Lumen
{
    // Windows 系统代理设置 (WinINet API)
    // 通过注册表 + WinINet 设置 HTTP 代理
    public static class SystemProxy
    {
        [DllImport("wininet.dll", SetLastError = true)]
        private static extern bool InternetSetOption(IntPtr hInternet, int dwOption,
            IntPtr lpBuffer, int dwBufferLength);

        private const int INTERNET_OPTION_SETTINGS_CHANGED = 39;
        private const int INTERNET_OPTION_REFRESH = 37;

        // 设置系统代理
        public static void SetProxy(string proxyStr)
        {
            // 写入注册表: HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings
            using (var key = Microsoft.Win32.Registry.CurrentUser.OpenSubKey(
                @"Software\Microsoft\Windows\CurrentVersion\Internet Settings", true))
            {
                key?.SetValue("ProxyEnable", 1);
                key?.SetValue("ProxyServer", proxyStr);
            }
            Refresh();
        }

        // 清除系统代理
        public static void ClearProxy()
        {
            using (var key = Microsoft.Win32.Registry.CurrentUser.OpenSubKey(
                @"Software\Microsoft\Windows\CurrentVersion\Internet Settings", true))
            {
                key?.SetValue("ProxyEnable", 0);
            }
            Refresh();
        }

        private static void Refresh()
        {
            InternetSetOption(IntPtr.Zero, INTERNET_OPTION_SETTINGS_CHANGED, IntPtr.Zero, 0);
            InternetSetOption(IntPtr.Zero, INTERNET_OPTION_REFRESH, IntPtr.Zero, 0);
        }
    }
}
