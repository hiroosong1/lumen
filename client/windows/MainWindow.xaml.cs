using System;
using System.Collections.ObjectModel;
using System.Diagnostics;
using System.IO;
using System.Net.Http;
using System.Threading.Tasks;
using System.Windows;
using System.Windows.Media;
using System.Windows.Threading;

namespace Lumen
{
    public partial class MainWindow : Window
    {
        private bool _isRunning;
        private readonly DispatcherTimer _statsTimer;
        private Process? _coreProcess;

        public ObservableCollection<ProxyNodeViewModel> ProxyNodes { get; } = new();

        public MainWindow()
        {
            InitializeComponent();
            ProxyList.ItemsSource = ProxyNodes;
            LoadConfig();

            _statsTimer = new DispatcherTimer { Interval = TimeSpan.FromSeconds(2) };
            _statsTimer.Tick += OnStatsTick;
        }

        private string GetConfigPath()
        {
            return Path.Combine(
                Environment.GetFolderPath(Environment.SpecialFolder.ApplicationData),
                "Lumen", "config.yaml");
        }

        private string GetCorePath()
        {
            // 优先从 bin 目录找，其次从 EXE 同目录找
            var binPath = Path.Combine(AppDomain.CurrentDomain.BaseDirectory, "bin", "lumen-core.exe");
            if (File.Exists(binPath)) return binPath;

            var exeDir = Path.GetDirectoryName(Process.GetCurrentProcess().MainModule?.FileName) ?? "";
            var exePath = Path.Combine(exeDir, "lumen-core.exe");
            if (File.Exists(exePath)) return exePath;

            // 默认假设在 bin 子目录
            return binPath;
        }

        private void LoadConfig()
        {
            var configPath = GetConfigPath();
            if (File.Exists(configPath))
            {
                LoadProxyNodes(configPath);
            }
            else
            {
                // 创建默认配置
                CreateDefaultConfig(configPath);
                ProxyNodes.Add(new ProxyNodeViewModel { Name = "请编辑配置文件", Type = "—" });
            }
        }

        private void CreateDefaultConfig(string path)
        {
            Directory.CreateDirectory(Path.GetDirectoryName(path)!);
            var defaultConfig = @"mode: rule
port: 7890

proxies:
  - name: ""我的节点""
    type: ss
    server: YOUR_VPS_IP
    port: 8388
    cipher: chacha20-ietf-poly1305
    password: ""YOUR_PASSWORD""

proxy-groups:
  - name: ""节点选择""
    type: select
    proxies:
      - ""我的节点""
      - DIRECT

rules:
  - domain-suffix,google.com,节点选择
  - domain-suffix,github.com,节点选择
  - domain-suffix,youtube.com,节点选择
  - domain-suffix,openai.com,节点选择
  - domain-keyword,google,节点选择
  - domain-suffix,baidu.com,DIRECT
  - domain-suffix,bilibili.com,DIRECT
  - match,节点选择
";
            File.WriteAllText(path, defaultConfig);
        }

        private void LoadProxyNodes(string path)
        {
            try
            {
                var lines = File.ReadAllLines(path);
                ProxyNodes.Clear();
                ProxyNodeViewModel? current = null;
                foreach (var line in lines)
                {
                    var trimmed = line.Trim();
                    if (trimmed.StartsWith("- name:"))
                    {
                        if (current != null) ProxyNodes.Add(current);
                        current = new ProxyNodeViewModel
                        {
                            Name = trimmed.Substring(7).Trim().Trim('"')
                        };
                    }
                    else if (current != null && trimmed.StartsWith("type:"))
                    {
                        current.Type = trimmed.Substring(5).Trim();
                    }
                    else if (current != null && trimmed.StartsWith("server:"))
                    {
                        current.Server = trimmed.Substring(7).Trim();
                    }
                }
                if (current != null) ProxyNodes.Add(current);
            }
            catch (Exception ex)
            {
                MessageBox.Show($"读取配置失败: {ex.Message}", "Lumen");
            }
        }

        private void Toggle_Click(object sender, RoutedEventArgs e)
        {
            if (_isRunning) Stop();
            else Start();
        }

        private void Start()
        {
            var configPath = GetConfigPath();
            if (!File.Exists(configPath))
            {
                MessageBox.Show("配置文件不存在: " + configPath, "Lumen");
                return;
            }

            var corePath = GetCorePath();
            if (!File.Exists(corePath))
            {
                MessageBox.Show($"找不到 lumen-core.exe:\n{corePath}\n请确保 bin/lumen-core.exe 存在。", "Lumen");
                return;
            }

            // 启动 Go 内核进程
            try
            {
                var psi = new ProcessStartInfo
                {
                    FileName = corePath,
                    Arguments = $"-c \"{configPath}\"",
                    UseShellExecute = false,
                    CreateNoWindow = true,
                    RedirectStandardOutput = true,
                    RedirectStandardError = true,
                };
                _coreProcess = Process.Start(psi);
            }
            catch (Exception ex)
            {
                MessageBox.Show($"启动内核失败: {ex.Message}", "Lumen");
                return;
            }

            _isRunning = true;
            StatusDot.Fill = new SolidColorBrush(Color.FromRgb(0x00, 0xC8, 0x53));
            StatusText.Text = "已连接";
            ToggleBtn.Content = "停止";
            ToggleBtn.IsChecked = true;

            // 设置系统代理
            SystemProxy.SetProxy("127.0.0.1:7890");
            _statsTimer.Start();
        }

        private void Stop()
        {
            // 停止内核进程
            if (_coreProcess != null && !_coreProcess.HasExited)
            {
                try { _coreProcess.Kill(); } catch { }
            }
            _coreProcess = null;

            _isRunning = false;
            StatusDot.Fill = new SolidColorBrush(Color.FromRgb(0x99, 0x99, 0x99));
            StatusText.Text = "未连接";
            ToggleBtn.Content = "启动";
            ToggleBtn.IsChecked = false;

            SystemProxy.ClearProxy();
            _statsTimer.Stop();
        }

        private void OnStatsTick(object? sender, EventArgs e)
        {
            // 检查内核进程是否还在
            if (_coreProcess == null || _coreProcess.HasExited)
            {
                Stop();
                return;
            }

            // 更新统计（从内核输出解析，或显示运行时间）
            UploadText.Text = "—";
            DownloadText.Text = "—";
            ConnectText.Text = "运行中";
        }

        private void Subscription_Click(object sender, RoutedEventArgs e)
        {
            var dialog = new SubscriptionWindow { Owner = this };
            dialog.ShowDialog();
            if (dialog.DialogResult == true && !string.IsNullOrEmpty(dialog.SubscriptionURL))
            {
                _ = UpdateSubscriptionAsync(dialog.SubscriptionURL);
            }
        }

        private async Task UpdateSubscriptionAsync(string url)
        {
            try
            {
                using var client = new HttpClient();
                var content = await client.GetStringAsync(url);
                var configPath = GetConfigPath();
                Directory.CreateDirectory(Path.GetDirectoryName(configPath)!);
                await File.WriteAllTextAsync(configPath, content);
                LoadProxyNodes(configPath);
                MessageBox.Show("订阅更新成功", "Lumen");
            }
            catch (Exception ex)
            {
                MessageBox.Show($"订阅更新失败: {ex.Message}", "Lumen");
            }
        }

        private void Settings_Click(object sender, RoutedEventArgs e)
        {
            var dialog = new SettingsWindow { Owner = this };
            dialog.ShowDialog();
        }

        private void OpenConfig_Click(object sender, RoutedEventArgs e)
        {
            var configPath = GetConfigPath();
            if (File.Exists(configPath))
            {
                Process.Start("notepad.exe", configPath);
            }
            else
            {
                MessageBox.Show("配置文件不存在", "Lumen");
            }
        }
    }

    public class ProxyNodeViewModel
    {
        public string Name { get; set; } = "";
        public string Type { get; set; } = "";
        public string Server { get; set; } = "";
    }

    public class ProxyStats
    {
        public long Upload { get; set; }
        public long Download { get; set; }
        public long Connects { get; set; }
    }
}
