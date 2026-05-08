package template

func BuildOrderCreatedEmail(name, orderCode, expiredAt, service string) string {
	return `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Pesanan Berhasil Dibuat</title>
</head>
<body style="margin:0;padding:0;background-color:#f5f0eb;font-family:Arial,sans-serif;">

  <table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f5f0eb;padding:24px 0;">
    <tr>
      <td align="center">
        <table width="100%" cellpadding="0" cellspacing="0" style="max-width:430px;background:#ffffff;border-radius:24px;overflow:hidden;border:1px solid #e7e5e4;box-shadow:0 4px 24px rgba(0,0,0,0.08);">

          <!-- Banner -->
          <tr>
            <td style="padding:16px 16px 0 16px;">
              <div style="border-radius:16px;overflow:hidden;background:#d6d3d1;height:120px;text-align:center;line-height:120px;font-size:36px;">
                🖨️
              </div>
            </td>
          </tr>

          <!-- Title -->
          <tr>
            <td style="padding:24px 24px 4px 24px;text-align:center;">
              <h1 style="margin:0;font-size:22px;font-weight:700;color:#1c1917;letter-spacing:-0.5px;">
                Pesanan Berhasil Dibuat
              </h1>
              <p style="margin:6px 0 0 0;font-size:13px;color:#78716c;">
                Terima kasih telah memesan
              </p>
            </td>
          </tr>

          <!-- Content -->
          <tr>
            <td style="padding:20px 24px;">

              <p style="margin:0 0 16px 0;font-size:14px;color:#44403c;">
                Halo <strong style="color:#1c1917;">` + name + `</strong>,
              </p>
              <p style="margin:0 0 20px 0;font-size:14px;color:#44403c;line-height:1.6;">
                Pesanan Anda telah berhasil dibuat. Berikut detail pesanan Anda:
              </p>

              <!-- Service Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:14px 16px;margin-bottom:20px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Layanan</p>
                <p style="margin:0;font-size:15px;font-weight:700;color:#1c1917;">` + service + `</p>
              </div>

              <!-- Order Code Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:16px;text-align:center;margin-bottom:20px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Kode Pesanan</p>
                <p style="margin:0;font-size:28px;font-weight:700;color:#4f46e5;letter-spacing:6px;">` + orderCode + `</p>
              </div>

              <!-- Expired Warning -->
              <div style="background:#fef2f2;border:1px solid #fecaca;border-radius:12px;padding:14px 16px;margin-bottom:20px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#ef4444;text-transform:uppercase;letter-spacing:1px;font-weight:600;">Batas Waktu Pembayaran</p>
                <p style="margin:0;font-size:15px;font-weight:700;color:#dc2626;">` + expiredAt + `</p>
              </div>

              <p style="margin:0;font-size:12px;color:#a8a29e;line-height:1.6;">
                Jika Anda tidak merasa membuat pesanan ini, abaikan email ini.
              </p>

            </td>
          </tr>

          <!-- Divider -->
          <tr>
            <td style="padding:0 24px;">
              <hr style="border:none;border-top:1px dashed #e7e5e4;margin:0;">
            </td>
          </tr>

          <!-- Footer -->
          <tr>
            <td style="padding:20px 24px;text-align:center;">
              <p style="margin:0;font-size:11px;color:#a8a29e;">
                &copy; 2025 Your App. All rights reserved.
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

func BuildOrderCancelledEmail(name, orderCode, service string) string {
	return `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Pesanan Dibatalkan</title>
</head>
<body style="margin:0;padding:0;background-color:#f5f0eb;font-family:Arial,sans-serif;">

  <table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f5f0eb;padding:24px 0;">
    <tr>
      <td align="center">
        <table width="100%" cellpadding="0" cellspacing="0" style="max-width:430px;background:#ffffff;border-radius:24px;overflow:hidden;border:1px solid #e7e5e4;box-shadow:0 4px 24px rgba(0,0,0,0.08);">

          <!-- Banner -->
          <tr>
            <td style="padding:16px 16px 0 16px;">
              <div style="border-radius:16px;overflow:hidden;background:#fee2e2;height:120px;text-align:center;line-height:120px;font-size:48px;">
                ❌
              </div>
            </td>
          </tr>

          <!-- Title -->
          <tr>
            <td style="padding:24px 24px 4px 24px;text-align:center;">
              <h1 style="margin:0;font-size:22px;font-weight:700;color:#1c1917;letter-spacing:-0.5px;">
                Pesanan Dibatalkan
              </h1>
              <p style="margin:6px 0 0 0;font-size:13px;color:#78716c;">
                Pesanan Anda telah dibatalkan
              </p>
            </td>
          </tr>

          <!-- Content -->
          <tr>
            <td style="padding:20px 24px;">

              <p style="margin:0 0 16px 0;font-size:14px;color:#44403c;">
                Halo <strong style="color:#1c1917;">` + name + `</strong>,
              </p>
              <p style="margin:0 0 20px 0;font-size:14px;color:#44403c;line-height:1.6;">
                Pesanan Anda dengan detail berikut telah dibatalkan:
              </p>

              <!-- Service Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:14px 16px;margin-bottom:20px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Layanan</p>
                <p style="margin:0;font-size:15px;font-weight:700;color:#1c1917;">` + service + `</p>
              </div>

              <!-- Order Code Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:16px;text-align:center;margin-bottom:20px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Kode Pesanan</p>
                <p style="margin:0;font-size:28px;font-weight:700;color:#ef4444;letter-spacing:6px;">` + orderCode + `</p>
              </div>

              <!-- Info -->
              <div style="background:#fef2f2;border:1px solid #fecaca;border-radius:12px;padding:14px 16px;margin-bottom:20px;">
                <p style="margin:0;font-size:13px;color:#dc2626;line-height:1.6;">
                  Jika Anda merasa tidak membatalkan pesanan ini, segera hubungi tim support kami.
                </p>
              </div>

              <p style="margin:0;font-size:12px;color:#a8a29e;line-height:1.6;">
                Anda dapat membuat pesanan baru kapan saja.
              </p>

            </td>
          </tr>

          <!-- Divider -->
          <tr>
            <td style="padding:0 24px;">
              <hr style="border:none;border-top:1px dashed #e7e5e4;margin:0;">
            </td>
          </tr>

          <!-- Footer -->
          <tr>
            <td style="padding:20px 24px;text-align:center;">
              <p style="margin:0;font-size:11px;color:#a8a29e;">
                &copy; 2025 Your App. All rights reserved.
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

func BuildOrderExpiredEmail(name, orderCode, service string) string {
	return `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Pesanan Kadaluarsa</title>
</head>
<body style="margin:0;padding:0;background-color:#f5f0eb;font-family:Arial,sans-serif;">

  <table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f5f0eb;padding:24px 0;">
    <tr>
      <td align="center">
        <table width="100%" cellpadding="0" cellspacing="0" style="max-width:430px;background:#ffffff;border-radius:24px;overflow:hidden;border:1px solid #e7e5e4;box-shadow:0 4px 24px rgba(0,0,0,0.08);">

          <!-- Banner -->
          <tr>
            <td style="padding:16px 16px 0 16px;">
              <div style="border-radius:16px;overflow:hidden;background:#fef3c7;height:120px;text-align:center;line-height:120px;font-size:48px;">
                ⏰
              </div>
            </td>
          </tr>

          <!-- Title -->
          <tr>
            <td style="padding:24px 24px 4px 24px;text-align:center;">
              <h1 style="margin:0;font-size:22px;font-weight:700;color:#1c1917;letter-spacing:-0.5px;">
                Pesanan Kadaluarsa
              </h1>
              <p style="margin:6px 0 0 0;font-size:13px;color:#78716c;">
                Batas waktu pembayaran telah berakhir
              </p>
            </td>
          </tr>

          <!-- Content -->
          <tr>
            <td style="padding:20px 24px;">

              <p style="margin:0 0 16px 0;font-size:14px;color:#44403c;">
                Halo <strong style="color:#1c1917;">` + name + `</strong>,
              </p>
              <p style="margin:0 0 20px 0;font-size:14px;color:#44403c;line-height:1.6;">
                Pesanan Anda dengan detail berikut telah kadaluarsa karena melewati batas waktu pembayaran:
              </p>

              <!-- Service Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:14px 16px;margin-bottom:20px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Layanan</p>
                <p style="margin:0;font-size:15px;font-weight:700;color:#1c1917;">` + service + `</p>
              </div>

              <!-- Order Code Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:16px;text-align:center;margin-bottom:20px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Kode Pesanan</p>
                <p style="margin:0;font-size:28px;font-weight:700;color:#d97706;letter-spacing:6px;">` + orderCode + `</p>
              </div>

              <!-- Info -->
              <div style="background:#fffbeb;border:1px solid #fde68a;border-radius:12px;padding:14px 16px;margin-bottom:20px;">
                <p style="margin:0;font-size:13px;color:#b45309;line-height:1.6;">
                  Pesanan otomatis dibatalkan karena pembayaran tidak diselesaikan tepat waktu.
                </p>
              </div>

              <p style="margin:0;font-size:12px;color:#a8a29e;line-height:1.6;">
                Anda dapat membuat pesanan baru kapan saja.
              </p>

            </td>
          </tr>

          <!-- Divider -->
          <tr>
            <td style="padding:0 24px;">
              <hr style="border:none;border-top:1px dashed #e7e5e4;margin:0;">
            </td>
          </tr>

          <!-- Footer -->
          <tr>
            <td style="padding:20px 24px;text-align:center;">
              <p style="margin:0;font-size:11px;color:#a8a29e;">
                &copy; 2025 Your App. All rights reserved.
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

func BuildOrderPaymentSuccessEmail(name, orderCode, service, amount string) string {
	return `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Pembayaran Berhasil</title>
</head>
<body style="margin:0;padding:0;background-color:#f5f0eb;font-family:Arial,sans-serif;">

  <table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f5f0eb;padding:24px 0;">
    <tr>
      <td align="center">
        <table width="100%" cellpadding="0" cellspacing="0" style="max-width:430px;background:#ffffff;border-radius:24px;overflow:hidden;border:1px solid #e7e5e4;box-shadow:0 4px 24px rgba(0,0,0,0.08);">

          <!-- Banner -->
          <tr>
            <td style="padding:16px 16px 0 16px;">
              <div style="border-radius:16px;overflow:hidden;background:#f0fdf4;height:120px;text-align:center;line-height:120px;font-size:48px;">
                ✅
              </div>
            </td>
          </tr>

          <!-- Title -->
          <tr>
            <td style="padding:24px 24px 4px 24px;text-align:center;">
              <h1 style="margin:0;font-size:22px;font-weight:700;color:#1c1917;letter-spacing:-0.5px;">
                Pembayaran Berhasil
              </h1>
              <p style="margin:6px 0 0 0;font-size:13px;color:#78716c;">
                Pembayaran Anda sedang menunggu di konfirmasi
              </p>
            </td>
          </tr>

          <!-- Content -->
          <tr>
            <td style="padding:20px 24px;">

              <p style="margin:0 0 16px 0;font-size:14px;color:#44403c;">
                Halo <strong style="color:#1c1917;">` + name + `</strong>,
              </p>
              <p style="margin:0 0 20px 0;font-size:14px;color:#44403c;line-height:1.6;">
                Pembayaran Anda telah berhasil. Pembayaran Anda kini sedang diproses oleh tim percetakan kami.
              </p>

              <!-- Service Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:14px 16px;margin-bottom:16px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Layanan</p>
                <p style="margin:0;font-size:15px;font-weight:700;color:#1c1917;">` + service + `</p>
              </div>

              <!-- Order Code Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:16px;text-align:center;margin-bottom:16px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Kode Pesanan</p>
                <p style="margin:0;font-size:28px;font-weight:700;color:#16a34a;letter-spacing:6px;">` + orderCode + `</p>
              </div>

              <!-- Amount Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:14px 16px;margin-bottom:16px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Total Pembayaran</p>
                <p style="margin:0;font-size:15px;font-weight:700;color:#1c1917;">` + amount + `</p>
              </div>

              <!-- Success Info -->
              <div style="background:#f0fdf4;border:1px solid #bbf7d0;border-radius:12px;padding:14px 16px;margin-bottom:20px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#16a34a;text-transform:uppercase;letter-spacing:1px;font-weight:600;">🎉 Pesanan Diproses</p>
                <p style="margin:0;font-size:13px;color:#15803d;line-height:1.6;">
                  Tim kami akan segera mengerjakan pesanan Anda. Terima kasih telah mempercayai layanan kami.
                </p>
              </div>

              <p style="margin:0;font-size:12px;color:#a8a29e;line-height:1.6;">
                Jika ada pertanyaan, silakan hubungi tim support kami.
              </p>

            </td>
          </tr>

          <!-- Divider -->
          <tr>
            <td style="padding:0 24px;">
              <hr style="border:none;border-top:1px dashed #e7e5e4;margin:0;">
            </td>
          </tr>

          <!-- Footer -->
          <tr>
            <td style="padding:20px 24px;text-align:center;">
              <p style="margin:0;font-size:11px;color:#a8a29e;">
                &copy; 2025 Your App. All rights reserved.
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

func BuildOrderPaymentConfirmedEmail(name, orderCode, service string) string {
	return `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Pembayaran Berhasil Dikonfirmasi</title>
</head>
<body style="margin:0;padding:0;background-color:#f5f0eb;font-family:Arial,sans-serif;">

  <table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f5f0eb;padding:24px 0;">
    <tr>
      <td align="center">
        <table width="100%" cellpadding="0" cellspacing="0" style="max-width:430px;background:#ffffff;border-radius:24px;overflow:hidden;border:1px solid #e7e5e4;box-shadow:0 4px 24px rgba(0,0,0,0.08);">

          <!-- Banner -->
          <tr>
            <td style="padding:16px 16px 0 16px;">
              <div style="border-radius:16px;overflow:hidden;background:#f0fdf4;height:120px;text-align:center;line-height:120px;font-size:48px;">
                ✅
              </div>
            </td>
          </tr>

          <!-- Title -->
          <tr>
            <td style="padding:24px 24px 4px 24px;text-align:center;">
              <h1 style="margin:0;font-size:22px;font-weight:700;color:#1c1917;letter-spacing:-0.5px;">
                Pembayaran Dikonfirmasi
              </h1>
              <p style="margin:6px 0 0 0;font-size:13px;color:#78716c;">
                Pembayaran Anda sudah dikonfirmasi dan sedang dalam proses
              </p>
            </td>
          </tr>

          <!-- Content -->
          <tr>
            <td style="padding:20px 24px;">

              <p style="margin:0 0 16px 0;font-size:14px;color:#44403c;">
                Halo <strong style="color:#1c1917;">` + name + `</strong>,
              </p>
              <p style="margin:0 0 20px 0;font-size:14px;color:#44403c;line-height:1.6;">
                Pembayaran Anda telah berhasil. Pembayaran Anda kini sedang diproses oleh tim percetakan kami.
              </p>

              <!-- Service Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:14px 16px;margin-bottom:16px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Layanan</p>
                <p style="margin:0;font-size:15px;font-weight:700;color:#1c1917;">` + service + `</p>
              </div>

              <!-- Order Code Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:16px;text-align:center;margin-bottom:16px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Kode Pesanan</p>
                <p style="margin:0;font-size:28px;font-weight:700;color:#16a34a;letter-spacing:6px;">` + orderCode + `</p>
              </div>

             

              <!-- Success Info -->
              <div style="background:#f0fdf4;border:1px solid #bbf7d0;border-radius:12px;padding:14px 16px;margin-bottom:20px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#16a34a;text-transform:uppercase;letter-spacing:1px;font-weight:600;">🎉 Pesanan Diproses</p>
                <p style="margin:0;font-size:13px;color:#15803d;line-height:1.6;">
                  Tim kami akan segera mengerjakan pesanan Anda. Terima kasih telah mempercayai layanan kami.
                </p>
              </div>

              <p style="margin:0;font-size:12px;color:#a8a29e;line-height:1.6;">
                Jika ada pertanyaan, silakan hubungi tim support kami.
              </p>

            </td>
          </tr>

          <!-- Divider -->
          <tr>
            <td style="padding:0 24px;">
              <hr style="border:none;border-top:1px dashed #e7e5e4;margin:0;">
            </td>
          </tr>

          <!-- Footer -->
          <tr>
            <td style="padding:20px 24px;text-align:center;">
              <p style="margin:0;font-size:11px;color:#a8a29e;">
                &copy; 2025 Your App. All rights reserved.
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

func BuildOrderRefundEmail(name, paymentCode, service, amount string) string {
	return `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Pengembalian Dana (Refund)</title>
</head>
<body style="margin:0;padding:0;background-color:#f5f0eb;font-family:Arial,sans-serif;">

  <table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f5f0eb;padding:24px 0;">
    <tr>
      <td align="center">
        <table width="100%" cellpadding="0" cellspacing="0" style="max-width:430px;background:#ffffff;border-radius:24px;overflow:hidden;border:1px solid #e7e5e4;box-shadow:0 4px 24px rgba(0,0,0,0.08);">

          <!-- Banner -->
          <tr>
            <td style="padding:16px 16px 0 16px;">
              <div style="border-radius:16px;overflow:hidden;background:#eff6ff;height:120px;text-align:center;line-height:120px;font-size:48px;">
                💸
              </div>
            </td>
          </tr>

          <!-- Title -->
          <tr>
            <td style="padding:24px 24px 4px 24px;text-align:center;">
              <h1 style="margin:0;font-size:22px;font-weight:700;color:#1c1917;letter-spacing:-0.5px;">
                Pengembalian Dana
              </h1>
              <p style="margin:6px 0 0 0;font-size:13px;color:#78716c;">
                Pesanan Anda ditolak oleh admin
              </p>
            </td>
          </tr>

          <!-- Content -->
          <tr>
            <td style="padding:20px 24px;">

              <p style="margin:0 0 16px 0;font-size:14px;color:#44403c;">
                Halo <strong style="color:#1c1917;">` + name + `</strong>,
              </p>
              <p style="margin:0 0 20px 0;font-size:14px;color:#44403c;line-height:1.6;">
                Mohon maaf, pesanan Anda <strong>ditolak</strong> oleh admin. Dana Anda akan segera dikembalikan dengan detail berikut:
              </p>

              <!-- Service Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:14px 16px;margin-bottom:16px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Layanan</p>
                <p style="margin:0;font-size:15px;font-weight:700;color:#1c1917;">` + service + `</p>
              </div>

              <!-- Payment Code Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:16px;text-align:center;margin-bottom:16px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Kode Pembayaran</p>
                <p style="margin:0;font-size:28px;font-weight:700;color:#2563eb;letter-spacing:6px;">` + paymentCode + `</p>
              </div>

              <!-- Amount Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:14px 16px;margin-bottom:16px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Jumlah Refund</p>
                <p style="margin:0;font-size:15px;font-weight:700;color:#1c1917;">` + amount + `</p>
              </div>

              <!-- Info Box -->
              <div style="background:#eff6ff;border:1px solid #bfdbfe;border-radius:12px;padding:14px 16px;margin-bottom:20px;">
                <p style="margin:0 0 4px 0;font-size:11px;color:#2563eb;text-transform:uppercase;letter-spacing:1px;font-weight:600;">ℹ️ Informasi Refund</p>
                <p style="margin:0;font-size:13px;color:#1d4ed8;line-height:1.6;">
                  Proses pengembalian dana akan dilakukan dalam <strong>1-3 hari kerja</strong>. Hubungi kami jika ada pertanyaan.
                </p>
              </div>

              <p style="margin:0;font-size:12px;color:#a8a29e;line-height:1.6;">
                Anda dapat membuat pesanan baru kapan saja. Kami mohon maaf atas ketidaknyamanan ini.
              </p>

            </td>
          </tr>

          <!-- Divider -->
          <tr>
            <td style="padding:0 24px;">
              <hr style="border:none;border-top:1px dashed #e7e5e4;margin:0;">
            </td>
          </tr>

          <!-- Footer -->
          <tr>
            <td style="padding:20px 24px;text-align:center;">
              <p style="margin:0;font-size:11px;color:#a8a29e;">
                &copy; 2025 Your App. All rights reserved.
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
