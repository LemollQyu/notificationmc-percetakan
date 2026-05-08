package template

// admin
func BuildAdminNewOrderEmail(customerName, orderCode, service, expiredAt, amount string) string {
	return `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Order Masuk - ` + orderCode + `</title>
</head>
<body style="margin:0;padding:0;background-color:#0f172a;font-family:Arial,sans-serif;">

  <table width="100%" cellpadding="0" cellspacing="0" style="background-color:#0f172a;padding:24px 0;">
    <tr>
      <td align="center">
        <table width="100%" cellpadding="0" cellspacing="0" style="max-width:430px;background:#1e293b;border-radius:24px;overflow:hidden;border:1px solid #334155;box-shadow:0 4px 32px rgba(0,0,0,0.4);">

          <!-- Banner -->
          <tr>
            <td style="padding:16px 16px 0 16px;">
              <div style="border-radius:16px;overflow:hidden;background:linear-gradient(135deg,#1d4ed8,#4f46e5);height:120px;text-align:center;line-height:120px;font-size:48px;">
                📦
              </div>
            </td>
          </tr>

          <!-- Badge -->
          <tr>
            <td style="padding:16px 24px 0 24px;text-align:center;">
              <span style="display:inline-block;background:#166534;color:#86efac;font-size:11px;font-weight:700;letter-spacing:1.5px;text-transform:uppercase;padding:4px 12px;border-radius:999px;">
                ● Order Baru Masuk
              </span>
            </td>
          </tr>

          <!-- Title -->
          <tr>
            <td style="padding:12px 24px 4px 24px;text-align:center;">
              <h1 style="margin:0;font-size:22px;font-weight:700;color:#f1f5f9;letter-spacing:-0.5px;">
                Ada Pesanan Baru!
              </h1>
              <p style="margin:6px 0 0 0;font-size:13px;color:#94a3b8;">
                Segera proses pesanan ini
              </p>
            </td>
          </tr>

          <!-- Content -->
          <tr>
            <td style="padding:20px 24px;">

              <p style="margin:0 0 20px 0;font-size:14px;color:#94a3b8;line-height:1.6;">
                Customer <strong style="color:#f1f5f9;">` + customerName + `</strong> baru saja membuat pesanan dan menunggu untuk diproses.
              </p>

              <!-- Order Code Box -->
              <div style="background:#0f172a;border:1px solid #334155;border-radius:12px;padding:16px;text-align:center;margin-bottom:16px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#64748b;text-transform:uppercase;letter-spacing:1px;">Kode Pesanan</p>
                <p style="margin:0;font-size:28px;font-weight:700;color:#818cf8;letter-spacing:6px;">` + orderCode + `</p>
              </div>

              <!-- Detail Grid -->
              <table width="100%" cellpadding="0" cellspacing="0" style="margin-bottom:16px;">
                <tr>
                  <td width="48%" style="padding-right:8px;">
                    <div style="background:#0f172a;border:1px solid #334155;border-radius:12px;padding:14px 16px;">
                      <p style="margin:0 0 4px 0;font-size:11px;color:#64748b;text-transform:uppercase;letter-spacing:1px;">Layanan</p>
                      <p style="margin:0;font-size:14px;font-weight:700;color:#f1f5f9;">` + service + `</p>
                    </div>
                  </td>
                  <td width="4%"></td>
                  <td width="48%" style="padding-left:8px;">
                    <div style="background:#0f172a;border:1px solid #334155;border-radius:12px;padding:14px 16px;">
                      <p style="margin:0 0 4px 0;font-size:11px;color:#64748b;text-transform:uppercase;letter-spacing:1px;">Total</p>
                      <p style="margin:0;font-size:14px;font-weight:700;color:#34d399;">` + amount + `</p>
                    </div>
                  </td>
                </tr>
              </table>

              <!-- Customer Box -->
              <div style="background:#0f172a;border:1px solid #334155;border-radius:12px;padding:14px 16px;margin-bottom:16px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#64748b;text-transform:uppercase;letter-spacing:1px;">Customer</p>
                <p style="margin:0;font-size:15px;font-weight:700;color:#f1f5f9;">` + customerName + `</p>
              </div>

              <!-- Expiry Warning -->
              <div style="background:#1c1008;border:1px solid #78350f;border-radius:12px;padding:14px 16px;margin-bottom:20px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#d97706;text-transform:uppercase;letter-spacing:1px;font-weight:600;">⏳ Batas Waktu Pembayaran</p>
                <p style="margin:0;font-size:14px;font-weight:700;color:#fbbf24;">` + expiredAt + `</p>
              </div>

              <p style="margin:0;font-size:12px;color:#475569;line-height:1.6;">
                Email ini dikirim otomatis oleh sistem. Harap tidak membalas email ini.
              </p>

            </td>
          </tr>

          <!-- Divider -->
          <tr>
            <td style="padding:0 24px;">
              <hr style="border:none;border-top:1px dashed #334155;margin:0;">
            </td>
          </tr>

          <!-- Footer -->
          <tr>
            <td style="padding:20px 24px;text-align:center;">
              <p style="margin:0;font-size:11px;color:#475569;">
                &copy; 2025 Your App &mdash; Admin Notification System
              </p>
            </td>
          </tr>

        </table>
      </td>
    </tr>
  </table>

</body>
</html>`
}

func BuildAdminPaymentSuccessEmail(name, orderCode, service, amount string) string {
	return `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Pembayaran Berhasil - Admin</title>
</head>
<body style="margin:0;padding:0;background-color:#0f172a;font-family:Arial,sans-serif;">

  <table width="100%" cellpadding="0" cellspacing="0" style="background-color:#0f172a;padding:24px 0;">
    <tr>
      <td align="center">
        <table width="100%" cellpadding="0" cellspacing="0" style="max-width:430px;background:#1e293b;border-radius:24px;overflow:hidden;border:1px solid #334155;box-shadow:0 4px 32px rgba(0,0,0,0.4);">

          <!-- Banner -->
          <tr>
            <td style="padding:16px 16px 0 16px;">
              <div style="border-radius:16px;overflow:hidden;background:linear-gradient(135deg,#166534,#15803d);height:120px;text-align:center;line-height:120px;font-size:48px;">
                💰
              </div>
            </td>
          </tr>

          <!-- Badge -->
          <tr>
            <td style="padding:16px 24px 0 24px;text-align:center;">
              <span style="display:inline-block;background:#166534;color:#86efac;font-size:11px;font-weight:700;letter-spacing:1.5px;text-transform:uppercase;padding:4px 12px;border-radius:999px;">
                ● Pembayaran Berhasil
              </span>
            </td>
          </tr>

          <!-- Title -->
          <tr>
            <td style="padding:12px 24px 4px 24px;text-align:center;">
              <h1 style="margin:0;font-size:22px;font-weight:700;color:#f1f5f9;letter-spacing:-0.5px;">
                Pembayaran Telah Berhasil
              </h1>
              <p style="margin:6px 0 0 0;font-size:13px;color:#94a3b8;">
                Segera proses pesanan ini
              </p>
            </td>
          </tr>

          <!-- Content -->
          <tr>
            <td style="padding:20px 24px;">

              <p style="margin:0 0 20px 0;font-size:14px;color:#94a3b8;line-height:1.6;">
                Pembayaran dari customer <strong style="color:#f1f5f9;">` + name + `</strong> telah berhasil. Pesanan siap untuk diproses.
              </p>

              <!-- Order Code Box -->
              <div style="background:#0f172a;border:1px solid #334155;border-radius:12px;padding:16px;text-align:center;margin-bottom:16px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#64748b;text-transform:uppercase;letter-spacing:1px;">Kode Pesanan</p>
                <p style="margin:0;font-size:28px;font-weight:700;color:#4ade80;letter-spacing:6px;">` + orderCode + `</p>
              </div>

              <!-- Detail Grid -->
              <table width="100%" cellpadding="0" cellspacing="0" style="margin-bottom:16px;">
                <tr>
                  <td width="48%" style="padding-right:8px;">
                    <div style="background:#0f172a;border:1px solid #334155;border-radius:12px;padding:14px 16px;">
                      <p style="margin:0 0 4px 0;font-size:11px;color:#64748b;text-transform:uppercase;letter-spacing:1px;">Layanan</p>
                      <p style="margin:0;font-size:14px;font-weight:700;color:#f1f5f9;">` + service + `</p>
                    </div>
                  </td>
                  <td width="4%"></td>
                  <td width="48%" style="padding-left:8px;">
                    <div style="background:#0f172a;border:1px solid #334155;border-radius:12px;padding:14px 16px;">
                      <p style="margin:0 0 4px 0;font-size:11px;color:#64748b;text-transform:uppercase;letter-spacing:1px;">Total</p>
                      <p style="margin:0;font-size:14px;font-weight:700;color:#4ade80;">` + amount + `</p>
                    </div>
                  </td>
                </tr>
              </table>

              <!-- Customer Box -->
              <div style="background:#0f172a;border:1px solid #334155;border-radius:12px;padding:14px 16px;margin-bottom:20px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#64748b;text-transform:uppercase;letter-spacing:1px;">Customer</p>
                <p style="margin:0;font-size:15px;font-weight:700;color:#f1f5f9;">` + name + `</p>
              </div>

              <p style="margin:0;font-size:12px;color:#475569;line-height:1.6;">
                Email ini dikirim otomatis oleh sistem. Harap tidak membalas email ini.
              </p>

            </td>
          </tr>

          <!-- Divider -->
          <tr>
            <td style="padding:0 24px;">
              <hr style="border:none;border-top:1px dashed #334155;margin:0;">
            </td>
          </tr>

          <!-- Footer -->
          <tr>
            <td style="padding:20px 24px;text-align:center;">
              <p style="margin:0;font-size:11px;color:#475569;">
                &copy; 2025 Your App &mdash; Admin Notification System
              </p>
            </td>
          </tr>

        </table>
      </td>
    </tr>
  </table>

</body>
</html>`
}
