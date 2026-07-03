using System.Windows;

namespace Lumen
{
    public partial class SubscriptionWindow : Window
    {
        public string SubscriptionURL => UrlBox.Text.Trim();

        public SubscriptionWindow()
        {
            InitializeComponent();
        }

        private void OK_Click(object sender, RoutedEventArgs e)
        {
            if (string.IsNullOrWhiteSpace(UrlBox.Text))
            {
                MessageBox.Show("请输入订阅地址", "Lumen");
                return;
            }
            DialogResult = true;
            Close();
        }

        private void Cancel_Click(object sender, RoutedEventArgs e)
        {
            DialogResult = false;
            Close();
        }
    }
}
