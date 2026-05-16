package template

// const storeHeader = `
//           <!-- Store Header -->
//           <tr>
//             <td style="padding:14px 24px 4px 24px;text-align:center;border-bottom:1px dashed #e7e5e4;">
//               <p style="margin:0;font-size:15px;font-weight:700;color:#1c1917;letter-spacing:-0.3px;">Fotocopy Nabila</p>
//               <p style="margin:2px 0 0 0;font-size:11px;color:#a8a29e;line-height:1.4;">Jl. Onggorawe 05/05, Prampelan Sayung, Demak</p>
//             </td>
//           </tr>`

// const storeFooter = `
//           <!-- Divider -->
//           <tr>
//             <td style="padding:0 24px;">
//               <hr style="border:none;border-top:1px dashed #e7e5e4;margin:0;">
//             </td>
//           </tr>

//           <!-- Footer -->
//           <tr>
//             <td style="padding:16px 24px;text-align:center;">
//               <p style="margin:0;font-size:11px;font-weight:700;color:#57534e;">Fotocopy Nabila</p>
//               <p style="margin:2px 0 0 0;font-size:10px;color:#a8a29e;">Jl. Onggorawe 05/05, Prampelan Sayung, Demak</p>
//               <p style="margin:6px 0 0 0;font-size:10px;color:#a8a29e;">&copy; 2025 Fotocopy Nabila. All rights reserved.</p>
//             </td>
//           </tr>`

// admin
func BuildAdminNewOrderEmail(customerName, orderCode, service, expiredAt, amount string) string {
	return `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Order Masuk - ` + orderCode + `</title>
</head>
<body style="margin:0;padding:0;background-color:#f5f0eb;font-family:Arial,sans-serif;">

  <table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f5f0eb;padding:24px 0;">
    <tr>
      <td align="center">
        <table width="100%" cellpadding="0" cellspacing="0" style="max-width:430px;background:#ffffff;border-radius:24px;overflow:hidden;border:1px solid #e7e5e4;box-shadow:0 4px 24px rgba(0,0,0,0.08);">

          <!-- Banner -->
          <tr>
            <td style="padding:16px 16px 0 16px;">
              <div style="border-radius:16px;overflow:hidden;background:#e0e7ff;height:120px;text-align:center;line-height:120px;font-size:48px;">
                &#128230;
              </div>
            </td>
          </tr>

          ` + storeHeader + `

          <!-- Badge -->
          <tr>
            <td style="padding:16px 24px 0 24px;text-align:center;">
              <span style="display:inline-block;background:#dcfce7;color:#166534;font-size:10px;font-weight:700;letter-spacing:1.5px;text-transform:uppercase;padding:3px 12px;border-radius:999px;">
                &#9679; Order Baru Masuk
              </span>
            </td>
          </tr>

          <!-- Title -->
          <tr>
            <td style="padding:10px 24px 4px 24px;text-align:center;">
              <h1 style="margin:0;font-size:20px;font-weight:700;color:#1c1917;letter-spacing:-0.5px;">
                Ada Pesanan Baru!
              </h1>
              <p style="margin:4px 0 0 0;font-size:12px;color:#78716c;">
                Segera proses pesanan ini
              </p>
            </td>
          </tr>

          <!-- Content -->
          <tr>
            <td style="padding:16px 24px;">

              <p style="margin:0 0 16px 0;font-size:13px;color:#44403c;line-height:1.6;">
                Customer <strong style="color:#1c1917;">` + customerName + `</strong> baru saja membuat pesanan dan menunggu untuk diproses.
              </p>

              <!-- Order Code Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:14px;text-align:center;margin-bottom:12px;">
                <p style="margin:0 0 3px 0;font-size:10px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Kode Pesanan</p>
                <p style="margin:0;font-size:26px;font-weight:700;color:#4f46e5;letter-spacing:6px;">` + orderCode + `</p>
              </div>

              <!-- Detail Grid -->
              <table width="100%" cellpadding="0" cellspacing="0" style="margin-bottom:12px;">
                <tr>
                  <td width="48%" style="padding-right:6px;">
                    <div style="background:#f3f4f6;border-radius:12px;padding:12px 14px;">
                      <p style="margin:0 0 3px 0;font-size:10px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Layanan</p>
                      <p style="margin:0;font-size:13px;font-weight:700;color:#1c1917;">` + service + `</p>
                    </div>
                  </td>
                  <td width="4%"></td>
                  <td width="48%" style="padding-left:6px;">
                    <div style="background:#f3f4f6;border-radius:12px;padding:12px 14px;">
                      <p style="margin:0 0 3px 0;font-size:10px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Total</p>
                      <p style="margin:0;font-size:13px;font-weight:700;color:#16a34a;">` + amount + `</p>
                    </div>
                  </td>
                </tr>
              </table>

              <!-- Customer Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:12px 14px;margin-bottom:12px;">
                <p style="margin:0 0 3px 0;font-size:10px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Customer</p>
                <p style="margin:0;font-size:14px;font-weight:700;color:#1c1917;">` + customerName + `</p>
              </div>

              <!-- Expiry Warning -->
              <div style="background:#fffbeb;border:1px solid #fde68a;border-radius:12px;padding:12px 14px;margin-bottom:16px;">
                <p style="margin:0 0 3px 0;font-size:10px;color:#d97706;text-transform:uppercase;letter-spacing:1px;font-weight:600;">&#9203; Batas Waktu Pembayaran</p>
                <p style="margin:0;font-size:13px;font-weight:700;color:#b45309;">` + expiredAt + `</p>
              </div>

              <p style="margin:0;font-size:11px;color:#a8a29e;line-height:1.6;">
                Email ini dikirim otomatis oleh sistem. Harap tidak membalas email ini.
              </p>

            </td>
          </tr>

          ` + storeFooter + `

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
<body style="margin:0;padding:0;background-color:#f5f0eb;font-family:Arial,sans-serif;">

  <table width="100%" cellpadding="0" cellspacing="0" style="background-color:#f5f0eb;padding:24px 0;">
    <tr>
      <td align="center">
        <table width="100%" cellpadding="0" cellspacing="0" style="max-width:430px;background:#ffffff;border-radius:24px;overflow:hidden;border:1px solid #e7e5e4;box-shadow:0 4px 24px rgba(0,0,0,0.08);">

          <!-- Banner -->
          <tr>
            <td style="padding:16px 16px 0 16px;">
              <div style="border-radius:16px;overflow:hidden;background:#f0fdf4;height:120px;text-align:center;line-height:120px;font-size:48px;">
                &#128176;
              </div>
            </td>
          </tr>

          ` + storeHeader + `

          <!-- Badge -->
          <tr>
            <td style="padding:16px 24px 0 24px;text-align:center;">
              <span style="display:inline-block;background:#dcfce7;color:#166534;font-size:10px;font-weight:700;letter-spacing:1.5px;text-transform:uppercase;padding:3px 12px;border-radius:999px;">
                &#9679; Pembayaran Berhasil
              </span>
            </td>
          </tr>

          <!-- Title -->
          <tr>
            <td style="padding:10px 24px 4px 24px;text-align:center;">
              <h1 style="margin:0;font-size:20px;font-weight:700;color:#1c1917;letter-spacing:-0.5px;">
                Pembayaran Telah Berhasil
              </h1>
              <p style="margin:4px 0 0 0;font-size:12px;color:#78716c;">
                Segera proses pesanan ini
              </p>
            </td>
          </tr>

          <!-- Content -->
          <tr>
            <td style="padding:16px 24px;">

              <p style="margin:0 0 16px 0;font-size:13px;color:#44403c;line-height:1.6;">
                Pembayaran dari customer <strong style="color:#1c1917;">` + name + `</strong> telah berhasil. Pesanan siap untuk diproses.
              </p>

              <!-- Order Code Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:14px;text-align:center;margin-bottom:12px;">
                <p style="margin:0 0 3px 0;font-size:10px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Kode Pesanan</p>
                <p style="margin:0;font-size:26px;font-weight:700;color:#16a34a;letter-spacing:6px;">` + orderCode + `</p>
              </div>

              <!-- Detail Grid -->
              <table width="100%" cellpadding="0" cellspacing="0" style="margin-bottom:12px;">
                <tr>
                  <td width="48%" style="padding-right:6px;">
                    <div style="background:#f3f4f6;border-radius:12px;padding:12px 14px;">
                      <p style="margin:0 0 3px 0;font-size:10px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Layanan</p>
                      <p style="margin:0;font-size:13px;font-weight:700;color:#1c1917;">` + service + `</p>
                    </div>
                  </td>
                  <td width="4%"></td>
                  <td width="48%" style="padding-left:6px;">
                    <div style="background:#f3f4f6;border-radius:12px;padding:12px 14px;">
                      <p style="margin:0 0 3px 0;font-size:10px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Total</p>
                      <p style="margin:0;font-size:13px;font-weight:700;color:#16a34a;">` + amount + `</p>
                    </div>
                  </td>
                </tr>
              </table>

              <!-- Customer Box -->
              <div style="background:#f3f4f6;border-radius:12px;padding:12px 14px;margin-bottom:16px;">
                <p style="margin:0 0 3px 0;font-size:10px;color:#78716c;text-transform:uppercase;letter-spacing:1px;">Customer</p>
                <p style="margin:0;font-size:14px;font-weight:700;color:#1c1917;">` + name + `</p>
              </div>

              <p style="margin:0;font-size:11px;color:#a8a29e;line-height:1.6;">
                Email ini dikirim otomatis oleh sistem. Harap tidak membalas email ini.
              </p>

            </td>
          </tr>

          ` + storeFooter + `

        </table>
      </td>
    </tr>
  </table>

</body>
</html>`
}
