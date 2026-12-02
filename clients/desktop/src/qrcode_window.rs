// QR Code Display Window for Bitmon Desktop
// Generates and renders a QR Code from Base64 or download URL for mobile camera transfer.

use qrcode::{Color, QrCode};
use std::cell::RefCell;
use std::ptr::{null, null_mut};
use windows_sys::Win32::Foundation::*;
use windows_sys::Win32::Graphics::Gdi::*;
use windows_sys::Win32::System::LibraryLoader::GetModuleHandleW;
use windows_sys::Win32::UI::WindowsAndMessaging::*;

const QR_WIN_WIDTH: i32 = 420;
const QR_WIN_HEIGHT: i32 = 490;

struct QrState {
    #[allow(dead_code)]
    hwnd: HWND,
    title: String,
    subtitle: String,
    payload: String,
    btn_label: String,
    success_msg: String,
    modules: Vec<Vec<bool>>,
    size: usize,
}

thread_local! {
    static QR_STATE: RefCell<Option<QrState>> = const { RefCell::new(None) };
}

fn wide(s: &str) -> Vec<u16> {
    s.encode_utf16().chain(Some(0)).collect()
}

fn paint_qrcode(hwnd: HWND) {
    unsafe {
        let mut ps: PAINTSTRUCT = std::mem::zeroed();
        let hdc = BeginPaint(hwnd, &mut ps);

        let mut client_rc: RECT = std::mem::zeroed();
        GetClientRect(hwnd, &mut client_rc);
        let w = client_rc.right - client_rc.left;
        let h = client_rc.bottom - client_rc.top;

        let mem_dc = CreateCompatibleDC(hdc);
        let mem_bmp = CreateCompatibleBitmap(hdc, w, h);
        let old_bmp = SelectObject(mem_dc, mem_bmp);

        // Background
        let bg_brush = CreateSolidBrush(0xFFFFFF);
        FillRect(mem_dc, &client_rc, bg_brush);
        DeleteObject(bg_brush);

        QR_STATE.with(|state_cell| {
            if let Some(state) = state_cell.borrow().as_ref() {
                // Header Title
                let u_title = wide(&state.title);
                TextOutW(mem_dc, 24, 18, u_title.as_ptr(), (u_title.len() - 1) as i32);

                // Subtitle
                let u_sub = wide(&state.subtitle);
                TextOutW(mem_dc, 24, 42, u_sub.as_ptr(), (u_sub.len() - 1) as i32);

                // Draw QR Code
                let n = state.size;
                let scale = (260 / n.max(1)).max(4) as i32;
                let total_qr_px = (n as i32) * scale;
                let ox = (w - total_qr_px) / 2;
                let oy = 74;

                // White border box
                let box_rc = RECT {
                    left: ox - 8,
                    top: oy - 8,
                    right: ox + total_qr_px + 8,
                    bottom: oy + total_qr_px + 8,
                };
                let pen = CreatePen(PS_SOLID as i32, 1, 0xCBD5E1);
                let old_pen = SelectObject(mem_dc, pen);
                RoundRect(mem_dc, box_rc.left, box_rc.top, box_rc.right, box_rc.bottom, 6, 6);
                SelectObject(mem_dc, old_pen);
                DeleteObject(pen);

                let black_brush = CreateSolidBrush(0x000000);
                for r in 0..n {
                    for c in 0..n {
                        if state.modules[r][c] {
                            let mx = ox + (c as i32) * scale;
                            let my = oy + (r as i32) * scale;
                            let m_rc = RECT {
                                left: mx,
                                top: my,
                                right: mx + scale,
                                bottom: my + scale,
                            };
                            FillRect(mem_dc, &m_rc, black_brush);
                        }
                    }
                }
                DeleteObject(black_brush);

                // Action button at bottom
                let btn_rc = RECT {
                    left: 36,
                    top: oy + total_qr_px + 20,
                    right: w - 36,
                    bottom: oy + total_qr_px + 54,
                };
                let btn_brush = CreateSolidBrush(0xF0FDF4);
                let btn_pen = CreatePen(PS_SOLID as i32, 1, 0x22C55E);
                let old_b = SelectObject(mem_dc, btn_brush);
                let old_p = SelectObject(mem_dc, btn_pen);
                RoundRect(mem_dc, btn_rc.left, btn_rc.top, btn_rc.right, btn_rc.bottom, 6, 6);
                SelectObject(mem_dc, old_b);
                SelectObject(mem_dc, old_p);
                DeleteObject(btn_brush);
                DeleteObject(btn_pen);

                let btn_txt = wide(&state.btn_label);
                SetTextColor(mem_dc, 0x166534);
                SetBkMode(mem_dc, TRANSPARENT as i32);
                TextOutW(mem_dc, 48, oy + total_qr_px + 29, btn_txt.as_ptr(), (btn_txt.len() - 1) as i32);
            }
        });

        BitBlt(hdc, 0, 0, w, h, mem_dc, 0, 0, SRCCOPY);
        SelectObject(mem_dc, old_bmp);
        DeleteObject(mem_bmp);
        DeleteDC(mem_dc);
        EndPaint(hwnd, &ps);
    }
}

unsafe extern "system" fn qrcode_wndproc(hwnd: HWND, msg: u32, wp: WPARAM, lp: LPARAM) -> LRESULT {
    match msg {
        WM_PAINT => {
            paint_qrcode(hwnd);
            0
        }
        WM_LBUTTONDOWN => {
            let y = ((lp >> 16) & 0xFFFF) as i16 as i32;
            if y >= 340 && y <= 450 {
                QR_STATE.with(|cell| {
                    if let Some(state) = cell.borrow().as_ref() {
                        crate::farm_window::copy_to_clipboard(hwnd, &state.payload);
                        unsafe {
                            MessageBoxW(
                                hwnd,
                                wide(&state.success_msg).as_ptr(),
                                wide("Bitmon").as_ptr(),
                                MB_OK | MB_ICONINFORMATION,
                            );
                        }
                    }
                });
            }
            0
        }
        WM_CLOSE => {
            ShowWindow(hwnd, SW_HIDE);
            0
        }
        WM_DESTROY => {
            QR_STATE.with(|cell| *cell.borrow_mut() = None);
            0
        }
        _ => DefWindowProcW(hwnd, msg, wp, lp),
    }
}

pub fn show_generic_qr_dialog(
    parent: HWND,
    win_title: &str,
    title: &str,
    subtitle: &str,
    payload: &str,
    btn_label: &str,
    success_msg: &str,
) {
    let qr = match QrCode::new(payload.as_bytes()) {
        Ok(code) => code,
        Err(_) => return,
    };

    let n = qr.width();
    let mut modules = vec![vec![false; n]; n];
    for (i, &color) in qr.to_colors().iter().enumerate() {
        let r = i / n;
        let c = i % n;
        modules[r][c] = color == Color::Dark;
    }

    unsafe {
        let hinst = GetModuleHandleW(null());
        let class_name = wide("BitmonQrCodeWindow");

        let mut wc: WNDCLASSW = std::mem::zeroed();
        wc.hInstance = hinst;
        wc.hCursor = LoadCursorW(null_mut(), IDC_ARROW);
        wc.lpfnWndProc = Some(qrcode_wndproc);
        wc.lpszClassName = class_name.as_ptr();
        wc.hbrBackground = (COLOR_WINDOW + 1) as HBRUSH;
        RegisterClassW(&wc);

        let hwnd = CreateWindowExW(
            0,
            class_name.as_ptr(),
            wide(win_title).as_ptr(),
            WS_OVERLAPPED | WS_CAPTION | WS_SYSMENU,
            CW_USEDEFAULT,
            CW_USEDEFAULT,
            QR_WIN_WIDTH,
            QR_WIN_HEIGHT,
            parent,
            null_mut(),
            hinst,
            null(),
        );

        if !hwnd.is_null() {
            let state = QrState {
                hwnd,
                title: title.to_string(),
                subtitle: subtitle.to_string(),
                payload: payload.to_string(),
                btn_label: btn_label.to_string(),
                success_msg: success_msg.to_string(),
                modules,
                size: n,
            };
            QR_STATE.with(|cell| *cell.borrow_mut() = Some(state));

            ShowWindow(hwnd, SW_SHOW);
            SetForegroundWindow(hwnd);
        }
    }
}

pub fn show_qrcode_dialog(parent: HWND, name: &str, b64: &str) {
    show_generic_qr_dialog(
        parent,
        &format!("📷 Bitmon QR Code — {}", name),
        &format!("📷 Transferir {} (Checkout)", name),
        "Aponte o app Android. O Bitmon no PC agora está 'Em Viagem':",
        b64,
        "📋 Copiar Base64 p/ Área de Transferência",
        "Código Base64 copiado para a Área de Transferência!",
    );
}

pub fn show_apk_qrcode_dialog(parent: HWND, download_url: &str) {
    show_generic_qr_dialog(
        parent,
        "📱 Instalar Bitmon no Celular (APK)",
        "📱 Baixar Bitmon para Android (APK)",
        "Aponte a câmera do celular para baixar direto pelo Wi-Fi:",
        download_url,
        "📋 Copiar Link de Download do APK",
        &format!("Link de download copiado com sucesso!\n\n{}", download_url),
    );
}
