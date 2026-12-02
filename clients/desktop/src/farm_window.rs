// Native Farm Hub & Transport Window for Bitmon Desktop
// Pure Win32 GDI rendering: Pasture (3x2 grid), Inspector, Care and Transport actions.

use crate::bitmon::Bitmon;
use crate::discovery;
use crate::farm::FarmState;
use crate::qrcode_window;
use crate::relay;

use std::cell::RefCell;
use std::path::PathBuf;
use std::ptr::{null, null_mut};
use std::time::Duration;
use windows_sys::Win32::Foundation::*;
use windows_sys::Win32::Graphics::Gdi::*;
use windows_sys::Win32::System::DataExchange::*;
use windows_sys::Win32::System::LibraryLoader::GetModuleHandleW;
use windows_sys::Win32::System::Memory::*;
use windows_sys::Win32::UI::Controls::Dialogs::*;
use windows_sys::Win32::UI::WindowsAndMessaging::*;

const CF_UNICODETEXT: u32 = 13;

const MENU_SEND_LAN: usize = 3000;
const MENU_SEND_QR: usize = 3001;
const MENU_SEND_CLOUD: usize = 3002;
const MENU_SEND_FILE: usize = 3003;
const MENU_SEND_APK: usize = 3004;

const MENU_RECV_SCAN: usize = 3011;
const MENU_RECV_CHECKIN: usize = 3012;
const MENU_RECV_CLOUD: usize = 3013;
const MENU_RECV_FILE: usize = 3014;

const WIN_WIDTH: i32 = 740;
const WIN_HEIGHT: i32 = 580;

pub struct FarmWindow {
    pub hwnd: HWND,
    pub farm: FarmState,
    pub selected_slot: usize,
    pub status_banner: Option<(String, u32)>,
    #[allow(dead_code)]
    pub parent_hwnd: HWND,
}

thread_local! {
    static FARM_WIN: RefCell<Option<FarmWindow>> = const { RefCell::new(None) };
}

fn with_farm<R>(f: impl FnOnce(&mut FarmWindow) -> R) -> Option<R> {
    FARM_WIN.with(|w| w.try_borrow_mut().ok().and_then(|mut w| w.as_mut().map(f)))
}

pub fn refresh_farm_window() {
    with_farm(|win| {
        win.farm.refresh();
        let is_in_transit = win.farm.slots.get(0).map(|s| s.pet.is_in_transit()).unwrap_or(false);
        if is_in_transit {
            win.status_banner = Some(("🎒 Bitmon transportado para o celular!".to_string(), 0x0284c7));
        } else {
            win.status_banner = Some(("🎉 Bitmon recebido no PC com sucesso!".to_string(), 0x166534));
        }
        unsafe {
            InvalidateRect(win.hwnd, null(), 1);
            UpdateWindow(win.hwnd);
        }
    });
}

fn wide(s: &str) -> Vec<u16> {
    s.encode_utf16().chain(Some(0)).collect()
}

fn wide_filter(filters: &[(&str, &str)]) -> Vec<u16> {
    let mut out = Vec::new();
    for (label, pattern) in filters {
        out.extend(label.encode_utf16());
        out.push(0);
        out.extend(pattern.encode_utf16());
        out.push(0);
    }
    out.push(0);
    out
}

pub fn copy_to_clipboard(hwnd: HWND, text: &str) -> bool {
    unsafe {
        if OpenClipboard(hwnd) == 0 {
            return false;
        }
        EmptyClipboard();
        let utf16: Vec<u16> = text.encode_utf16().chain(Some(0)).collect();
        let bytes_len = utf16.len() * 2;
        let hmem = GlobalAlloc(GMEM_MOVEABLE, bytes_len);
        if !hmem.is_null() {
            let ptr = GlobalLock(hmem) as *mut u16;
            std::ptr::copy_nonoverlapping(utf16.as_ptr(), ptr, utf16.len());
            GlobalUnlock(hmem);
            SetClipboardData(CF_UNICODETEXT, hmem);
        }
        CloseClipboard();
        true
    }
}

pub fn read_clipboard_text(hwnd: HWND) -> Option<String> {
    unsafe {
        if OpenClipboard(hwnd) == 0 {
            return None;
        }
        let hmem = GetClipboardData(CF_UNICODETEXT);
        if hmem.is_null() {
            CloseClipboard();
            return None;
        }
        let ptr = GlobalLock(hmem) as *const u16;
        if ptr.is_null() {
            CloseClipboard();
            return None;
        }
        let mut len = 0;
        while *ptr.add(len) != 0 {
            len += 1;
        }
        let slice = std::slice::from_raw_parts(ptr, len);
        let s = String::from_utf16_lossy(slice);
        GlobalUnlock(hmem);
        CloseClipboard();
        Some(s)
    }
}

pub fn pick_open_file(hwnd: HWND) -> Option<PathBuf> {
    unsafe {
        let mut file_buf = [0u16; 1024];
        let filter = wide_filter(&[("Arquivos Bitmon (*.bitmon)", "*.bitmon"), ("Todos os Arquivos (*.*)", "*.*")]);
        let mut ofn: OPENFILENAMEW = std::mem::zeroed();
        ofn.lStructSize = std::mem::size_of::<OPENFILENAMEW>() as u32;
        ofn.hwndOwner = hwnd;
        ofn.lpstrFilter = filter.as_ptr();
        ofn.lpstrFile = file_buf.as_mut_ptr();
        ofn.nMaxFile = file_buf.len() as u32;
        ofn.Flags = OFN_FILEMUSTEXIST | OFN_PATHMUSTEXIST;

        if GetOpenFileNameW(&mut ofn) != 0 {
            let len = file_buf.iter().position(|&c| c == 0).unwrap_or(file_buf.len());
            let path_str = String::from_utf16_lossy(&file_buf[..len]);
            Some(PathBuf::from(path_str))
        } else {
            None
        }
    }
}

pub fn pick_save_file(hwnd: HWND, default_name: &str) -> Option<PathBuf> {
    unsafe {
        let mut file_buf = [0u16; 1024];
        let def_u16 = wide(default_name);
        let copy_len = def_u16.len().min(file_buf.len());
        file_buf[..copy_len].copy_from_slice(&def_u16[..copy_len]);

        let filter = wide_filter(&[("Arquivos Bitmon (*.bitmon)", "*.bitmon")]);
        let mut ofn: OPENFILENAMEW = std::mem::zeroed();
        ofn.lStructSize = std::mem::size_of::<OPENFILENAMEW>() as u32;
        ofn.hwndOwner = hwnd;
        ofn.lpstrFilter = filter.as_ptr();
        ofn.lpstrFile = file_buf.as_mut_ptr();
        ofn.nMaxFile = file_buf.len() as u32;
        ofn.Flags = OFN_OVERWRITEPROMPT | OFN_PATHMUSTEXIST;

        if GetSaveFileNameW(&mut ofn) != 0 {
            let len = file_buf.iter().position(|&c| c == 0).unwrap_or(file_buf.len());
            let path_str = String::from_utf16_lossy(&file_buf[..len]);
            Some(PathBuf::from(path_str))
        } else {
            None
        }
    }
}

// ---------------------------------------------------------------- GDI Helpers

fn draw_rect(hdc: HDC, rect: &RECT, bg_color: u32, border_color: u32) {
    unsafe {
        let brush = CreateSolidBrush(bg_color);
        let pen = CreatePen(PS_SOLID as i32, 1, border_color);
        let old_brush = SelectObject(hdc, brush);
        let old_pen = SelectObject(hdc, pen);

        RoundRect(hdc, rect.left, rect.top, rect.right, rect.bottom, 8, 8);

        SelectObject(hdc, old_brush);
        SelectObject(hdc, old_pen);
        DeleteObject(brush);
        DeleteObject(pen);
    }
}

fn draw_text(hdc: HDC, text: &str, x: i32, y: i32, color: u32, bold: bool, size: i32) {
    unsafe {
        let font = CreateFontW(
            size, 0, 0, 0,
            if bold { FW_BOLD as i32 } else { FW_NORMAL as i32 },
            0, 0, 0,
            DEFAULT_CHARSET as u32,
            OUT_DEFAULT_PRECIS as u32,
            CLIP_DEFAULT_PRECIS as u32,
            CLEARTYPE_QUALITY as u32,
            (DEFAULT_PITCH | FF_DONTCARE) as u32,
            wide("Segoe UI").as_ptr(),
        );
        let old_font = SelectObject(hdc, font);
        SetTextColor(hdc, color);
        SetBkMode(hdc, TRANSPARENT as i32);

        let u16_text = wide(text);
        TextOutW(hdc, x, y, u16_text.as_ptr(), (u16_text.len() - 1) as i32);

        SelectObject(hdc, old_font);
        DeleteObject(font);
    }
}

fn draw_progress_bar(hdc: HDC, x: i32, y: i32, w: i32, h: i32, val: u8, color: u32) {
    unsafe {
        let bg_rect = RECT { left: x, top: y, right: x + w, bottom: y + h };
        draw_rect(hdc, &bg_rect, 0xE2E8F0, 0xCBD5E1);

        let fill_w = ((w as f32) * (val.min(100) as f32 / 100.0)) as i32;
        if fill_w > 0 {
            let fill_rect = RECT { left: x + 1, top: y + 1, right: x + fill_w - 1, bottom: y + h - 1 };
            let brush = CreateSolidBrush(color);
            FillRect(hdc, &fill_rect, brush);
            DeleteObject(brush);
        }
    }
}

// ---------------------------------------------------------------- Farm Window Painting

fn paint_farm_window(hwnd: HWND) {
    unsafe {
        let mut ps: PAINTSTRUCT = std::mem::zeroed();
        let hdc = BeginPaint(hwnd, &mut ps);

        let mut client_rc: RECT = std::mem::zeroed();
        GetClientRect(hwnd, &mut client_rc);
        let w = client_rc.right - client_rc.left;
        let h = client_rc.bottom - client_rc.top;

        // Double buffering
        let mem_dc = CreateCompatibleDC(hdc);
        let mem_bmp = CreateCompatibleBitmap(hdc, w, h);
        let old_bmp = SelectObject(mem_dc, mem_bmp);

        // Background
        let bg_brush = CreateSolidBrush(0xF8FAFC);
        FillRect(mem_dc, &client_rc, bg_brush);
        DeleteObject(bg_brush);

        // Header Title
        draw_text(mem_dc, "🌾 Fazenda Bitmon — Pasto & Centro de Transporte", 24, 16, 0x0F172A, true, 20);
        draw_text(mem_dc, "Gerenciador nativo de criaturas, pasto da fazenda e conexão com a Nuvem / Rede Local.", 24, 40, 0x64748B, false, 13);

        // [ 📱 Compartilhar APK Mobile ] Header Button
        let apk_btn_rc = RECT { left: WIN_WIDTH - 230, top: 16, right: WIN_WIDTH - 24, bottom: 50 };
        draw_rect(mem_dc, &apk_btn_rc, 0xF0FDF4, 0x22C55E);
        draw_text(mem_dc, "📱 Compartilhar APK Mobile", WIN_WIDTH - 216, 25, 0x166534, true, 11);

        with_farm(|farm_win| {
            let slots = &farm_win.farm.slots;
            let active_idx = farm_win.farm.active_index;
            let selected_idx = farm_win.selected_slot;

            // ------------------------------------------------ Left: 3x2 Grid (Pasto)
            let grid_x = 24;
            let grid_y = 75;
            let slot_w = 160;
            let slot_h = 100;
            let gap_x = 12;
            let gap_y = 12;

            draw_text(mem_dc, "PASTO DOS BITMONS (6 SLOTS)", grid_x, grid_y - 20, 0x475569, true, 12);

            for i in 0..6 {
                let col = (i % 2) as i32;
                let row = (i / 2) as i32;
                let sx = grid_x + col * (slot_w + gap_x);
                let sy = grid_y + row * (slot_h + gap_y);
                let slot_rc = RECT { left: sx, top: sy, right: sx + slot_w, bottom: sy + slot_h };

                let is_selected = i == selected_idx;
                let is_active = i == active_idx;

                let (bg, border) = if is_selected {
                    (0xEFF6FF, 0x3B82F6) // Soft blue highlight
                } else if is_active {
                    (0xF0FDF4, 0x22C55E) // Soft green active
                } else {
                    (0xFFFFFF, 0xE2E8F0) // Clean white
                };

                draw_rect(mem_dc, &slot_rc, bg, border);

                if let Some(slot) = slots.get(i) {
                    let pet = &slot.pet;
                    let sp_name = match pet.species_id {
                        1 => "CyberLizard",
                        2 => "Axolotl",
                        3 => "SparkPup",
                        _ => "Bitmon",
                    };

                    draw_text(mem_dc, &pet.name, sx + 12, sy + 10, 0x0F172A, true, 14);
                    draw_text(mem_dc, &format!("{} • Nv. {}", sp_name, pet.level), sx + 12, sy + 28, 0x64748B, false, 12);

                    let sat = 100u8.saturating_sub(pet.hunger);
                    draw_text(mem_dc, &format!("🍖 {}%  ⚡ {}%  💖 {}%", sat, pet.energy, pet.happiness), sx + 12, sy + 50, 0x334155, false, 11);

                    if pet.is_in_transit() {
                        draw_text(mem_dc, "✈️ Em Viagem (Celular)", sx + 12, sy + 74, 0x7C3AED, true, 11);
                    } else if is_active {
                        draw_text(mem_dc, "⭐ Ativo na Tela", sx + 12, sy + 74, 0x16A34A, true, 11);
                    } else {
                        draw_text(mem_dc, "Clique para inspecionar", sx + 12, sy + 74, 0x94A3B8, false, 11);
                    }
                } else {
                    // Empty slot
                    draw_text(mem_dc, "+ Slot Vazio", sx + slot_w / 2 - 32, sy + slot_h / 2 - 8, 0x94A3B8, true, 13);
                }
            }

            // ------------------------------------------------ Right: Inspector Panel
            let insp_x = 380;
            let insp_y = 75;
            let insp_w = 330;
            let insp_h = 345;
            let insp_rc = RECT { left: insp_x, top: insp_y, right: insp_x + insp_w, bottom: insp_y + insp_h };

            draw_rect(mem_dc, &insp_rc, 0xFFFFFF, 0xE2E8F0);

            if let Some(slot) = slots.get(selected_idx) {
                let pet = &slot.pet;
                let sat = 100u8.saturating_sub(pet.hunger);
                let sp_name = match pet.species_id {
                    1 => "CyberLizard (Terra/Digital)",
                    2 => "Axolotl (Água/Místico)",
                    3 => "SparkPup (Elétrico/Luz)",
                    _ => "Espécie Bitmon",
                };

                draw_text(mem_dc, &pet.name, insp_x + 16, insp_y + 14, 0x0F172A, true, 18);
                if pet.is_in_transit() {
                    draw_text(mem_dc, "Status: ✈️ Em Viagem no Celular", insp_x + 16, insp_y + 36, 0x7C3AED, true, 12);
                } else {
                    draw_text(mem_dc, sp_name, insp_x + 16, insp_y + 36, 0x059669, true, 12);
                }
                draw_text(mem_dc, &format!("Nível {} • XP: {}", pet.level, pet.xp), insp_x + 16, insp_y + 54, 0x64748B, false, 12);

                // Status bars
                let bar_x = insp_x + 16;
                let bar_w = insp_w - 32;

                draw_text(mem_dc, &format!("🍖 Alimentado / Saciedade: {}%", sat), bar_x, insp_y + 74, 0x1E293B, true, 11);
                draw_progress_bar(mem_dc, bar_x, insp_y + 88, bar_w, 8, sat, 0x22C55E);

                draw_text(mem_dc, &format!("⚡ Energia: {}%", pet.energy), bar_x, insp_y + 100, 0x1E293B, true, 11);
                draw_progress_bar(mem_dc, bar_x, insp_y + 114, bar_w, 8, pet.energy, 0xEAB308);

                draw_text(mem_dc, &format!("💖 Felicidade: {}%", pet.happiness), bar_x, insp_y + 126, 0x1E293B, true, 11);
                draw_progress_bar(mem_dc, bar_x, insp_y + 140, bar_w, 8, pet.happiness, 0xEC4899);

                // Metadata
                let dna_hex = pet.genesis_dna.iter().map(|b| format!("{:02X}", b)).collect::<String>();
                draw_text(mem_dc, &format!("Geração: G{} • DNA: {}", pet.generation, &dna_hex[..12]), bar_x, insp_y + 158, 0x64748B, false, 11);
                let path_str = slot.path.file_name().and_then(|f| f.to_str()).unwrap_or("arquivo");
                draw_text(mem_dc, &format!("Arquivo: {}", path_str), bar_x, insp_y + 172, 0x94A3B8, false, 11);

                // Status Banner / Feedback
                if let Some((msg, color)) = &farm_win.status_banner {
                    let banner_rc = RECT { left: bar_x, top: insp_y + 190, right: bar_x + bar_w, bottom: insp_y + 214 };
                    draw_rect(mem_dc, &banner_rc, 0xF1F5F9, *color);
                    draw_text(mem_dc, msg, bar_x + 8, insp_y + 195, *color, true, 11);
                }

                // Care Action Buttons inside Inspector
                let btn_y = insp_y + 222;
                let btn_w = (bar_w - 16) / 3;

                if pet.is_in_transit() {
                    let transit_rc = RECT { left: bar_x, top: btn_y, right: bar_x + bar_w, bottom: btn_y + 36 };
                    draw_rect(mem_dc, &transit_rc, 0xF5F3FF, 0x7C3AED);
                    draw_text(mem_dc, "✈️ Mascote Viajando no Celular (Ações bloqueadas)", bar_x + 14, btn_y + 10, 0x6D28D9, true, 11);

                    // Botão de Check-in para retornar
                    let btn_active_rc = RECT { left: bar_x, top: btn_y + 46, right: bar_x + bar_w, bottom: btn_y + 82 };
                    draw_rect(mem_dc, &btn_active_rc, 0xEFF6FF, 0x2563EB);
                    draw_text(mem_dc, "📥 Fazer Check-in (Trazer de Volta do Celular)", bar_x + 20, btn_y + 57, 0x1D4ED8, true, 12);
                } else {
                    // [ Alimentar ]
                    let btn_feed_rc = RECT { left: bar_x, top: btn_y, right: bar_x + btn_w, bottom: btn_y + 36 };
                    draw_rect(mem_dc, &btn_feed_rc, 0xEFF6FF, 0x3B82F6);
                    draw_text(mem_dc, "🍖 Alimentar", bar_x + 10, btn_y + 10, 0x1D4ED8, true, 11);

                    // [ Brincar ]
                    let btn_play_rc = RECT { left: bar_x + btn_w + 8, top: btn_y, right: bar_x + 2 * btn_w + 8, bottom: btn_y + 36 };
                    draw_rect(mem_dc, &btn_play_rc, 0xFEFCE8, 0xCA8A04);
                    draw_text(mem_dc, "⭐ Brincar", bar_x + btn_w + 18, btn_y + 10, 0xA16207, true, 11);

                    // [ Dormir ]
                    let btn_rest_rc = RECT { left: bar_x + 2 * btn_w + 16, top: btn_y, right: bar_x + 3 * btn_w + 16, bottom: btn_y + 36 };
                    draw_rect(mem_dc, &btn_rest_rc, 0xF5F3FF, 0x7C3AED);
                    draw_text(mem_dc, "🌙 Descansar", bar_x + 2 * btn_w + 22, btn_y + 10, 0x6D28D9, true, 11);

                    // [ Tornar Mascote Ativo na Barra de Tarefas ]
                    let btn_active_rc = RECT { left: bar_x, top: btn_y + 46, right: bar_x + bar_w, bottom: btn_y + 82 };
                    let (ab_bg, ab_border, ab_txt) = if selected_idx == active_idx {
                        (0xDCFCE7, 0x22C55E, "⭐ Este Bitmon já é o Mascote Ativo na Tela")
                    } else {
                        (0x22C55E, 0x16A34A, "👉 Definir como Mascote Ativo na Barra")
                    };
                    draw_rect(mem_dc, &btn_active_rc, ab_bg, ab_border);
                    let txt_color = if selected_idx == active_idx { 0x166534 } else { 0xFFFFFF };
                    draw_text(mem_dc, ab_txt, bar_x + 28, btn_y + 57, txt_color, true, 12);
                }

                // [ 🧬 Mitose (Clonagem / Nova Geração) ]
                let btn_mit_rc = RECT { left: bar_x, top: btn_y + 88, right: bar_x + bar_w, bottom: btn_y + 116 };
                draw_rect(mem_dc, &btn_mit_rc, 0xFDF4FF, 0xC084FC);
                draw_text(mem_dc, "🧬 Realizar Mitose (Clonar Nova Linhagem)", bar_x + 40, btn_y + 94, 0x9333EA, true, 11);
            }

            // ------------------------------------------------ Bottom Toolbar: Transporte, Rede e Nuvem
            let tool_y = 440;
            let tool_h = 95;
            let tool_rc = RECT { left: 24, top: tool_y, right: WIN_WIDTH - 24, bottom: tool_y + tool_h };
            draw_rect(mem_dc, &tool_rc, 0xFFFFFF, 0xE2E8F0);

            draw_text(mem_dc, "CENTRAL DE TRANSPORTE & COMPARTILHAMENTO", 36, tool_y + 10, 0x475569, true, 11);

            let t_btn_y = tool_y + 28;
            let t_btn_h = 44;

            // [ 📤 Enviar Bitmon ]
            let btn_send_rc = RECT { left: 36, top: t_btn_y, right: 350, bottom: t_btn_y + t_btn_h };
            draw_rect(mem_dc, &btn_send_rc, 0xF0FDF4, 0x22C55E);
            draw_text(mem_dc, "📤 Enviar Bitmon", 50, t_btn_y + 6, 0x166534, true, 13);
            draw_text(mem_dc, "QR Code · Nuvem PIN · Exportar .bitmon", 50, t_btn_y + 24, 0x15803D, false, 10);

            // [ 📥 Receber Bitmon ]
            let btn_recv_rc = RECT { left: 374, top: t_btn_y, right: WIN_WIDTH - 36, bottom: t_btn_y + t_btn_h };
            draw_rect(mem_dc, &btn_recv_rc, 0xEFF6FF, 0x3B82F6);
            draw_text(mem_dc, "📥 Receber Bitmon", 388, t_btn_y + 6, 0x1D4ED8, true, 13);
            draw_text(mem_dc, "Radar Wi-Fi · Check-in · Resgatar Nuvem · Arquivo", 388, t_btn_y + 24, 0x2563EB, false, 10);

            // Helper text
            draw_text(mem_dc, "Dica: Clique em Enviar ou Receber para escolher o canal (QR Code, Rede Local Wi-Fi ou Nuvem).", 36, tool_y + 76, 0x94A3B8, false, 11);
        });

        // Blit to screen
        BitBlt(hdc, 0, 0, w, h, mem_dc, 0, 0, SRCCOPY);

        SelectObject(mem_dc, old_bmp);
        DeleteObject(mem_bmp);
        DeleteDC(mem_dc);
        EndPaint(hwnd, &ps);
    }
}

// ---------------------------------------------------------------- Farm Window Clicks

fn handle_farm_click(hwnd: HWND, x: i32, y: i32) {
    let mut needs_repaint = false;
    let mut update_main_companion = None;

    with_farm(|win| {
        // [ 📱 Compartilhar APK Mobile ] Header button click
        if x >= WIN_WIDTH - 230 && x <= WIN_WIDTH - 24 && y >= 16 && y <= 50 {
            let ip = crate::http_server::get_local_lan_ip();
            let url = format!("http://{}:8081/bitmon.apk", ip);
            copy_to_clipboard(hwnd, &url);
            win.status_banner = Some((format!("📱 Link do APK copiado: {}", url), 0x166534));
            needs_repaint = true;
            crate::qrcode_window::show_apk_qrcode_dialog(hwnd, &url);
            return;
        }

        // Check grid slot clicks (3x2)
        let grid_x = 24;
        let grid_y = 75;
        let slot_w = 160;
        let slot_h = 100;
        let gap_x = 12;
        let gap_y = 12;

        for i in 0..6 {
            let col = (i % 2) as i32;
            let row = (i / 2) as i32;
            let sx = grid_x + col * (slot_w + gap_x);
            let sy = grid_y + row * (slot_h + gap_y);
            if x >= sx && x <= sx + slot_w && y >= sy && y <= sy + slot_h {
                if i < win.farm.slots.len() {
                    win.selected_slot = i;
                    win.status_banner = None;
                    needs_repaint = true;
                }
                return;
            }
        }

        // Inspector actions
        let insp_x = 380;
        let insp_y = 75;
        let insp_w = 330;
        let bar_x = insp_x + 16;
        let bar_w = insp_w - 32;
        let btn_y = insp_y + 222;
        let btn_w = (bar_w - 16) / 3;

        let is_in_transit = win.farm.slots.get(win.selected_slot).map(|s| s.pet.is_in_transit()).unwrap_or(false);

        // [ Alimentar ]
        if x >= bar_x && x <= bar_x + btn_w && y >= btn_y && y <= btn_y + 36 {
            if is_in_transit {
                let name = win.farm.slots.get(win.selected_slot).map(|s| s.pet.name.clone()).unwrap_or_default();
                win.status_banner = Some((format!("✈️ {} está viajando no celular! Traga-o de volta via Check-in para cuidar.", name), 0x991B1B));
                needs_repaint = true;
                return;
            }
            if let Some(slot) = win.farm.slots.get_mut(win.selected_slot) {
                let _ok = slot.pet.feed(25);
                let _ = slot.pet.save_to_file(&slot.path);
                if win.selected_slot == win.farm.active_index {
                    update_main_companion = Some((slot.pet.clone(), slot.path.clone()));
                }
                win.status_banner = Some((
                    format!("🍖 {} foi alimentado! (+5 Feliz, +10 XP)", slot.pet.name),
                    0x166534,
                ));
                needs_repaint = true;
            }
            return;
        }

        // [ Brincar ]
        if x >= bar_x + btn_w + 8 && x <= bar_x + 2 * btn_w + 8 && y >= btn_y && y <= btn_y + 36 {
            if is_in_transit {
                let name = win.farm.slots.get(win.selected_slot).map(|s| s.pet.name.clone()).unwrap_or_default();
                win.status_banner = Some((format!("✈️ {} está viajando no celular! Traga-o de volta via Check-in para brincar.", name), 0x991B1B));
                needs_repaint = true;
                return;
            }
            if let Some(slot) = win.farm.slots.get_mut(win.selected_slot) {
                if slot.pet.energy < 10 {
                    win.status_banner = Some((
                        "⚡ Energia insuficiente para brincar! Coloque para descansar.".to_string(),
                        0x991B1B,
                    ));
                } else {
                    let (_, level_up) = slot.pet.play();
                    let _ = slot.pet.save_to_file(&slot.path);
                    if win.selected_slot == win.farm.active_index {
                        update_main_companion = Some((slot.pet.clone(), slot.path.clone()));
                    }
                    let msg = if level_up {
                        format!("⭐ {} subiu para o Nível {}!", slot.pet.name, slot.pet.level)
                    } else {
                        format!("⭐ {} brincou alegremente! (+15 Feliz, +25 XP)", slot.pet.name)
                    };
                    win.status_banner = Some((msg, 0x166534));
                }
                needs_repaint = true;
            }
            return;
        }

        // [ Descansar ]
        if x >= bar_x + 2 * btn_w + 16 && x <= bar_x + 3 * btn_w + 16 && y >= btn_y && y <= btn_y + 36 {
            if is_in_transit {
                let name = win.farm.slots.get(win.selected_slot).map(|s| s.pet.name.clone()).unwrap_or_default();
                win.status_banner = Some((format!("✈️ {} está viajando no celular! Traga-o de volta via Check-in para descansar.", name), 0x991B1B));
                needs_repaint = true;
                return;
            }
            if let Some(slot) = win.farm.slots.get_mut(win.selected_slot) {
                slot.pet.rest(40);
                let _ = slot.pet.save_to_file(&slot.path);
                if win.selected_slot == win.farm.active_index {
                    update_main_companion = Some((slot.pet.clone(), slot.path.clone()));
                }
                win.status_banner = Some((
                    format!("🌙 {} descansou e recuperou energia ao máximo!", slot.pet.name),
                    0x1E40AF,
                ));
                needs_repaint = true;
            }
            return;
        }

        // [ Tornar Mascote Ativo OU Fazer Check-in se estiver Em Viagem ]
        let btn_active_rc_y = btn_y + 46;
        if x >= bar_x && x <= bar_x + bar_w && y >= btn_active_rc_y && y <= btn_active_rc_y + 36 {
            if is_in_transit {
                if let Some(slot) = win.farm.slots.get_mut(win.selected_slot) {
                    let clip_opt = read_clipboard_text(hwnd);
                    let mut imported = None;
                    if let Some(clip) = clip_opt {
                        let clean = clip.trim().trim_start_matches("bitmon://").trim_start_matches("bitmon:").trim();
                        if let Ok(bytes) = relay::base64_decode(clean) {
                            if bytes.len() == crate::bitmon::PACKET_SIZE {
                                if let Ok(pet) = Bitmon::decode(&bytes) {
                                    imported = Some(pet);
                                }
                            }
                        }
                    }

                    if let Some(mut pet) = imported {
                        pet.health = crate::bitmon::HEALTH_NORMAL;
                        slot.pet = pet;
                        let _ = slot.pet.save_to_file(&slot.path);
                        if win.selected_slot == win.farm.active_index {
                            update_main_companion = Some((slot.pet.clone(), slot.path.clone()));
                        }
                        win.status_banner = Some((
                            format!("🎉 Check-in com sucesso! {} atualizado com Nível {} e {} XP!", slot.pet.name, slot.pet.level, slot.pet.xp),
                            0x166534,
                        ));
                    } else {
                        let ask = format!(
                            "O mascote [{}] está viajando no celular.\n\n• Para sincronizar o progresso ganho no celular, toque em 'Devolver ao PC' no celular (o PC agora escuta na porta 8081).\n• Ou toque em 'Exibir QR Code' no celular e copie o código.\n\nDeseja restaurar {} no PC agora mesmo?",
                            slot.pet.name, slot.pet.name
                        );
                        let resp = unsafe {
                            MessageBoxW(hwnd, wide(&ask).as_ptr(), wide("Check-in de Bitmon").as_ptr(), MB_YESNO | MB_ICONQUESTION)
                        };
                        if resp == IDYES {
                            slot.pet.health = crate::bitmon::HEALTH_NORMAL;
                            let _ = slot.pet.save_to_file(&slot.path);
                            if win.selected_slot == win.farm.active_index {
                                update_main_companion = Some((slot.pet.clone(), slot.path.clone()));
                            }
                            win.status_banner = Some((
                                format!("🎉 {} foi restaurado localmente na fazenda do PC!", slot.pet.name),
                                0x166534,
                            ));
                        }
                    }
                    needs_repaint = true;
                }
                return;
            }
            if win.farm.set_active(win.selected_slot) {
                let slot = win.farm.active_slot().clone();
                update_main_companion = Some((slot.pet, slot.path));
                win.status_banner = Some(("⭐ Mascote Ativo na Barra de Tarefas atualizado!".to_string(), 0x166534));
                needs_repaint = true;
            }
            return;
        }

        // [ 🧬 Mitose (Clonagem) ]
        let btn_mit_y = btn_y + 88;
        if x >= bar_x && x <= bar_x + bar_w && y >= btn_mit_y && y <= btn_mit_y + 28 {
            if is_in_transit {
                let name = win.farm.slots.get(win.selected_slot).map(|s| s.pet.name.clone()).unwrap_or_default();
                win.status_banner = Some((format!("✈️ {} está viajando no celular! Mitose indisponível.", name), 0x991B1B));
                needs_repaint = true;
                return;
            }
            if let Some(slot) = win.farm.slots.get(win.selected_slot) {
                let daughter = slot.pet.mitosis();
                let fname = format!("{}.bitmon", daughter.name.to_lowercase());
                if let Ok(idx) = win.farm.add_creature(daughter.clone(), &fname) {
                    win.selected_slot = idx;
                    win.status_banner = Some((
                        format!("🧬 Mitose realizada! Nova linhagem [{}] criada no pasto!", daughter.name),
                        0x9333EA,
                    ));
                    needs_repaint = true;
                }
            }
            return;
        }

        // ------------------------------------------------ Toolbar actions: Enviar e Receber Bitmon
        let tool_y = 440;
        let t_btn_y = tool_y + 28;
        let t_btn_h = 44;

        // [ 📤 Enviar Bitmon ]
        if x >= 36 && x <= 350 && y >= t_btn_y && y <= t_btn_y + t_btn_h {
            let choice = unsafe {
                let m = CreatePopupMenu();
                AppendMenuW(m, MF_STRING, MENU_SEND_LAN, wide("📡 Enviar via Rede Local (Radar LAN / Wi-Fi)").as_ptr());
                AppendMenuW(m, MF_STRING, MENU_SEND_QR, wide("📷 Gerar QR Code (Checkout para Celular)").as_ptr());
                AppendMenuW(m, MF_STRING, MENU_SEND_CLOUD, wide("☁️ Enviar para Nuvem (Código PIN)").as_ptr());
                AppendMenuW(m, MF_STRING, MENU_SEND_FILE, wide("💾 Exportar Arquivo (.bitmon)").as_ptr());
                AppendMenuW(m, MF_SEPARATOR, 0, null());
                AppendMenuW(m, MF_STRING, MENU_SEND_APK, wide("📱 Compartilhar Link do App Android (APK)").as_ptr());

                let mut pt = POINT { x: 0, y: 0 };
                GetCursorPos(&mut pt);
                SetForegroundWindow(hwnd);
                let c = TrackPopupMenu(m, TPM_RETURNCMD | TPM_LEFTBUTTON, pt.x, pt.y, 0, hwnd, null());
                DestroyMenu(m);
                c as usize
            };

            match choice {
                MENU_SEND_LAN => {
                    if let Some(slot) = win.farm.slots.get_mut(win.selected_slot) {
                        if slot.pet.is_in_transit() {
                            unsafe {
                                MessageBoxW(
                                    hwnd,
                                    wide("Este Bitmon já está em viagem no celular ou outro aparelho!").as_ptr(),
                                    wide("Aviso").as_ptr(),
                                    MB_OK | MB_ICONWARNING,
                                );
                            }
                        } else {
                            win.status_banner = Some(("📡 Varrendo a rede local para encontrar dispositivos...".to_string(), 0x1D4ED8));
                            unsafe { InvalidateRect(hwnd, null(), 1); UpdateWindow(hwnd); }

                            let local_ip = crate::http_server::get_local_lan_ip();
                            let devices: Vec<discovery::DiscoveredDevice> = discovery::scan_lan(Duration::from_millis(1500))
                                .into_iter()
                                .filter(|d| d.address != local_ip && d.address != "127.0.0.1")
                                .collect();

                            let target_to_send = if devices.is_empty() {
                                unsafe {
                                    MessageBoxW(
                                        hwnd,
                                        wide("Nenhum dispositivo Bitmon remoto foi encontrado na rede local.\n\nCertifique-se de que o aplicativo no celular ou outro PC está aberto no mesmo Wi-Fi.").as_ptr(),
                                        wide("Radar LAN").as_ptr(),
                                        MB_OK | MB_ICONINFORMATION,
                                    );
                                }
                                None
                            } else if devices.len() == 1 {
                                let dev = &devices[0];
                                let ask = format!(
                                    "Dispositivo encontrado na rede local:\n\n• {} ({})\n\nDeseja enviar [{}] para este dispositivo agora via Wi-Fi?",
                                    dev.node_id, dev.address, slot.pet.name
                                );
                                let resp = unsafe {
                                    MessageBoxW(hwnd, wide(&ask).as_ptr(), wide("Enviar via Rede Local").as_ptr(), MB_YESNO | MB_ICONQUESTION)
                                };
                                if resp == IDYES {
                                    Some(dev.clone())
                                } else {
                                    None
                                }
                            } else {
                                let dev_menu = unsafe { CreatePopupMenu() };
                                for (i, dev) in devices.iter().enumerate() {
                                    let label = format!("📱 {} ({})", dev.node_id, dev.address);
                                    unsafe {
                                        AppendMenuW(dev_menu, MF_STRING, 5000 + i, wide(&label).as_ptr());
                                    }
                                }
                                let mut pt = POINT { x: 0, y: 0 };
                                unsafe {
                                    GetCursorPos(&mut pt);
                                    SetForegroundWindow(hwnd);
                                }
                                let picked = unsafe {
                                    TrackPopupMenu(dev_menu, TPM_RETURNCMD | TPM_LEFTBUTTON, pt.x, pt.y, 0, hwnd, null()) as usize
                                };
                                unsafe { DestroyMenu(dev_menu); }
                                if picked >= 5000 && picked < 5000 + devices.len() {
                                    Some(devices[picked - 5000].clone())
                                } else {
                                    None
                                }
                            };

                            if let Some(target) = target_to_send {
                                win.status_banner = Some((format!("🚀 Enviando {} para {}...", slot.pet.name, target.address), 0x1D4ED8));
                                unsafe { InvalidateRect(hwnd, null(), 1); UpdateWindow(hwnd); }

                                match discovery::send_device(&target, &slot.pet) {
                                    Ok(()) => {
                                        slot.pet.health = crate::bitmon::HEALTH_IN_TRANSIT;
                                        slot.pet.generation = slot.pet.generation.wrapping_add(1);
                                        let _ = slot.pet.save_to_file(&slot.path);

                                        if win.selected_slot == win.farm.active_index {
                                            update_main_companion = Some((slot.pet.clone(), slot.path.clone()));
                                        }

                                        win.status_banner = Some((
                                            format!("🎉 {} enviado com sucesso para {}!", slot.pet.name, target.node_id),
                                            0x166534,
                                        ));
                                        needs_repaint = true;
                                        unsafe {
                                            MessageBoxW(
                                                hwnd,
                                                wide(&format!("🎉 {} foi enviado com sucesso para {}!\nO Bitmon agora está no dispositivo remoto.", slot.pet.name, target.node_id)).as_ptr(),
                                                wide("Envio Concluído").as_ptr(),
                                                MB_OK | MB_ICONINFORMATION,
                                            );
                                        }
                                    }
                                    Err(e) => {
                                        win.status_banner = Some((format!("❌ Falha ao enviar: {}", e), 0x991B1B));
                                        needs_repaint = true;
                                        unsafe {
                                            MessageBoxW(
                                                hwnd,
                                                wide(&format!("Não foi possível enviar a criatura via LAN:\n\n{}", e)).as_ptr(),
                                                wide("Erro no Envio").as_ptr(),
                                                MB_OK | MB_ICONERROR,
                                            );
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
                MENU_SEND_QR => {
                    if let Some(slot) = win.farm.slots.get_mut(win.selected_slot) {
                        let mut traveler = slot.pet.clone();
                        traveler.health = crate::bitmon::HEALTH_NORMAL;
                        let b64 = relay::base64_encode(&traveler.encode());

                        slot.pet.health = crate::bitmon::HEALTH_IN_TRANSIT;
                        let _ = slot.pet.save_to_file(&slot.path);

                        if win.selected_slot == win.farm.active_index {
                            update_main_companion = Some((slot.pet.clone(), slot.path.clone()));
                        }

                        win.status_banner = Some((
                            format!("✈️ {} transferido para o celular! O Bitmon local agora está 'Em Viagem'.", slot.pet.name),
                            0x1E40AF,
                        ));
                        needs_repaint = true;
                        qrcode_window::show_qrcode_dialog(hwnd, &slot.pet.name, &b64);
                    }
                }
                MENU_SEND_CLOUD => {
                    if let Some(slot) = win.farm.slots.get(win.selected_slot) {
                        match relay::deposit(&slot.pet, relay::DEFAULT_RELAY_HOST, relay::DEFAULT_RELAY_PORT) {
                            Ok(code) => {
                                let msg = format!(
                                    "Criatura [{}] depositada na nuvem!\n\nSeu CÓDIGO de 6 dígitos é:\n>>>  {}  <<<\n\nDigite este código no aplicativo Android para resgatá-lo!\n(Válido por 10 minutos)",
                                    slot.pet.name, code
                                );
                                copy_to_clipboard(hwnd, &code);
                                unsafe {
                                    MessageBoxW(hwnd, wide(&msg).as_ptr(), wide("Cloud Relay — Código de Resgate").as_ptr(), MB_OK | MB_ICONINFORMATION);
                                }
                                win.status_banner = Some((format!("☁️ Código [{}] gerado e copiado!", code), 0x166534));
                                needs_repaint = true;
                            }
                            Err(e) => {
                                let err_msg = format!("Não foi possível conectar ao Cloud Relay:\n{}\n\nVerifique se o relay está ativo na porta 9999.", e);
                                unsafe {
                                    MessageBoxW(hwnd, wide(&err_msg).as_ptr(), wide("Erro de Conexão com a Nuvem").as_ptr(), MB_OK | MB_ICONWARNING);
                                }
                            }
                        }
                    }
                }
                MENU_SEND_FILE => {
                    if let Some(slot) = win.farm.slots.get(win.selected_slot) {
                        let def_name = slot.path.file_name().and_then(|f| f.to_str()).unwrap_or("bitmon.bitmon");
                        if let Some(dest_path) = pick_save_file(hwnd, def_name) {
                            if slot.pet.save_to_file(&dest_path).is_ok() {
                                win.status_banner = Some(("💾 Arquivo exportado com sucesso!".to_string(), 0x166534));
                                needs_repaint = true;
                            }
                        }
                    }
                }
                MENU_SEND_APK => {
                    let ip = crate::http_server::get_local_lan_ip();
                    let url = format!("http://{}:8081/bitmon.apk", ip);
                    copy_to_clipboard(hwnd, &url);
                    win.status_banner = Some((format!("📱 Link do APK copiado: {}", url), 0x166534));
                    needs_repaint = true;
                    crate::qrcode_window::show_apk_qrcode_dialog(hwnd, &url);
                }
                _ => {}
            }
            return;
        }

        // [ 📥 Receber Bitmon ]
        if x >= 374 && x <= WIN_WIDTH - 36 && y >= t_btn_y && y <= t_btn_y + t_btn_h {
            let choice = unsafe {
                let m = CreatePopupMenu();
                AppendMenuW(m, MF_STRING, MENU_RECV_SCAN, wide("📡 Buscar na Rede Local (Radar LAN / Wi-Fi)").as_ptr());
                AppendMenuW(m, MF_STRING, MENU_RECV_CHECKIN, wide("📥 Fazer Check-in do Celular (Área de Transferência)").as_ptr());
                AppendMenuW(m, MF_STRING, MENU_RECV_CLOUD, wide("☁️ Resgatar da Nuvem (Código PIN)").as_ptr());
                AppendMenuW(m, MF_STRING, MENU_RECV_FILE, wide("📁 Importar Arquivo (.bitmon)").as_ptr());

                let mut pt = POINT { x: 0, y: 0 };
                GetCursorPos(&mut pt);
                SetForegroundWindow(hwnd);
                let c = TrackPopupMenu(m, TPM_RETURNCMD | TPM_LEFTBUTTON, pt.x, pt.y, 0, hwnd, null());
                DestroyMenu(m);
                c as usize
            };

            match choice {
                MENU_RECV_SCAN => {
                    win.status_banner = Some(("📡 Varrendo a rede local via UDP 9999...".to_string(), 0x1D4ED8));
                    unsafe { InvalidateRect(hwnd, null(), 1); UpdateWindow(hwnd); }

                    let devices = discovery::scan_lan(Duration::from_millis(1500));
                    let local_ip = crate::http_server::get_local_lan_ip();

                    // Dispositivos remotos com mascotes disponíveis (exclui o próprio PC)
                    let remote_target = devices.iter().find(|d| d.address != local_ip && d.address != "127.0.0.1" && !d.bitmons.is_empty());

                    if let Some(target_dev) = remote_target {
                        let pet_name = target_dev.bitmons.first().map(|s| s.as_str()).unwrap_or("Bitmon");
                        let ask = format!(
                            "Dispositivo encontrado na rede local:\n\n• {} ({}:{})\n  Mascote: [{}]\n\nDeseja importar/transportar {} para a sua Fazenda no PC agora?",
                            target_dev.node_id, target_dev.address, target_dev.http_port, pet_name, pet_name
                        );
                        let resp = unsafe {
                            MessageBoxW(hwnd, wide(&ask).as_ptr(), wide("Importar da Rede Local").as_ptr(), MB_YESNO | MB_ICONQUESTION)
                        };
                        if resp == IDYES {
                            win.status_banner = Some((format!("🚀 Importando {} de {}...", pet_name, target_dev.address), 0x1D4ED8));
                            unsafe { InvalidateRect(hwnd, null(), 1); UpdateWindow(hwnd); }

                            match discovery::checkout_device(target_dev) {
                                Ok(mut pet) => {
                                    pet.health = crate::bitmon::HEALTH_NORMAL;
                                    let fname = format!("{}.bitmon", pet.name.to_lowercase());
                                    if let Ok(idx) = win.farm.add_creature(pet.clone(), &fname) {
                                        win.selected_slot = idx;
                                        if idx == win.farm.active_index {
                                            let slot = win.farm.active_slot().clone();
                                            update_main_companion = Some((slot.pet, slot.path));
                                        }
                                        win.status_banner = Some((
                                            format!("🎉 {} importado com sucesso de {}!", pet.name, target_dev.node_id),
                                            0x166534,
                                        ));
                                        unsafe {
                                            MessageBoxW(
                                                hwnd,
                                                wide(&format!("🎉 {} foi importado com sucesso para a Fazenda do PC!", pet.name)).as_ptr(),
                                                wide("Sucesso no Transporte").as_ptr(),
                                                MB_OK | MB_ICONINFORMATION,
                                            );
                                        }
                                    }
                                }
                                Err(e) => {
                                    win.status_banner = Some((format!("❌ Falha ao importar: {}", e), 0x991B1B));
                                    unsafe {
                                        MessageBoxW(
                                            hwnd,
                                            wide(&format!("Não foi possível importar a criatura:\n\n{}", e)).as_ptr(),
                                            wide("Erro de Transporte").as_ptr(),
                                            MB_OK | MB_ICONERROR,
                                        );
                                    }
                                }
                            }
                        }
                    } else if devices.is_empty() {
                        unsafe {
                            MessageBoxW(
                                hwnd,
                                wide("Nenhum outro nó Bitmon respondeu ao broadcast UDP 9999.\n\nCertifique-se de que o app Android está aberto no mesmo Wi-Fi.").as_ptr(),
                                wide("Varredura de Rede Concluída").as_ptr(),
                                MB_OK | MB_ICONINFORMATION,
                            );
                        }
                    } else {
                        let mut report = format!("📡 Dispositivos encontrados na rede ({}):\n\n", devices.len());
                        for d in &devices {
                            report.push_str(&format!("• {} ({}:{})\n  Monstros: {:?}\n\n", d.node_id, d.address, d.http_port, d.bitmons));
                        }
                        report.push_str("Nenhum mascote ativo disponível para importação nos dispositivos remotos.");
                        unsafe {
                            MessageBoxW(
                                hwnd,
                                wide(&report).as_ptr(),
                                wide("Dispositivos Encontrados").as_ptr(),
                                MB_OK | MB_ICONINFORMATION,
                            );
                        }
                    }
                    win.status_banner = Some(("Varredura de rede finalizada.".to_string(), 0x475569));
                    needs_repaint = true;
                }
                MENU_RECV_CHECKIN => {
                    let clip_opt = read_clipboard_text(hwnd);
                    let mut imported = None;
                    if let Some(clip) = clip_opt {
                        let clean = clip.trim().trim_start_matches("bitmon://").trim_start_matches("bitmon:").trim();
                        if let Ok(bytes) = relay::base64_decode(clean) {
                            if bytes.len() == crate::bitmon::PACKET_SIZE {
                                if let Ok(pet) = Bitmon::decode(&bytes) {
                                    imported = Some(pet);
                                }
                            }
                        }
                    }

                    if let Some(mut pet) = imported {
                        pet.health = crate::bitmon::HEALTH_NORMAL;
                        let fname = format!("{}.bitmon", pet.name.to_lowercase());
                        if let Ok(idx) = win.farm.add_creature(pet.clone(), &fname) {
                            win.selected_slot = idx;
                            if idx == win.farm.active_index {
                                let slot = win.farm.active_slot().clone();
                                update_main_companion = Some((slot.pet, slot.path));
                            }
                            win.status_banner = Some((
                                format!("🎉 Check-in com sucesso! {} importado com Nível {} e {} XP!", pet.name, pet.level, pet.xp),
                                0x166534,
                            ));
                        }
                    } else {
                        unsafe {
                            MessageBoxW(
                                hwnd,
                                wide("Para fazer check-in manual:\n1. No celular, toque em 'Exibir QR Code' e 'Copiar Código'.\n2. Cole ou clique em Check-in novamente aqui no PC.\n\n(Ou use 'Devolver ao PC' no celular via Wi-Fi porta 8081).").as_ptr(),
                                wide("Check-in de Bitmon").as_ptr(),
                                MB_OK | MB_ICONINFORMATION,
                            );
                        }
                    }
                    needs_repaint = true;
                }
                MENU_RECV_CLOUD => {
                    let clip_text = read_clipboard_text(hwnd).unwrap_or_default();
                    let norm_clip = relay::normalize_code(&clip_text);

                    let code_to_use = if norm_clip.len() == 6 {
                        let ask = format!("Deseja resgatar a criatura usando o código copiado [{}]?", norm_clip);
                        let resp = unsafe {
                            MessageBoxW(hwnd, wide(&ask).as_ptr(), wide("Resgatar da Nuvem").as_ptr(), MB_YESNO | MB_ICONQUESTION)
                        };
                        if resp == IDYES {
                            Some(norm_clip)
                        } else {
                            None
                        }
                    } else {
                        None
                    };

                    if let Some(code) = code_to_use {
                        match relay::claim(&code, relay::DEFAULT_RELAY_HOST, relay::DEFAULT_RELAY_PORT) {
                            Ok(pet) => {
                                let fname = format!("{}.bitmon", pet.name.to_lowercase());
                                if let Ok(idx) = win.farm.add_creature(pet, &fname) {
                                    win.selected_slot = idx;
                                    win.status_banner = Some(("Criatura resgatada da nuvem com sucesso!".to_string(), 0x166534));
                                    needs_repaint = true;
                                    unsafe {
                                        MessageBoxW(hwnd, wide("Criatura resgatada da nuvem e adicionada à fazenda!").as_ptr(), wide("Sucesso!").as_ptr(), MB_OK | MB_ICONINFORMATION);
                                    }
                                }
                            }
                            Err(e) => {
                                let err_msg = format!("Erro ao resgatar criatura da nuvem:\n{}", e);
                                unsafe {
                                    MessageBoxW(hwnd, wide(&err_msg).as_ptr(), wide("Falha no Resgate").as_ptr(), MB_OK | MB_ICONERROR);
                                }
                            }
                        }
                    } else {
                        unsafe {
                            MessageBoxW(
                                hwnd,
                                wide("Para resgatar da nuvem:\n1. Copie o código de 6 dígitos gerado no celular para a área de transferência (Ctrl+C).\n2. Clique em 'Resgatar' novamente.").as_ptr(),
                                wide("Como Resgatar").as_ptr(),
                                MB_OK | MB_ICONINFORMATION,
                            );
                        }
                    }
                    needs_repaint = true;
                }
                MENU_RECV_FILE => {
                    if let Some(src_path) = pick_open_file(hwnd) {
                        if let Ok(pet) = Bitmon::load_from_file(&src_path) {
                            let fname = src_path.file_name().and_then(|f| f.to_str()).unwrap_or("import.bitmon");
                            if let Ok(idx) = win.farm.add_creature(pet, fname) {
                                win.selected_slot = idx;
                                win.status_banner = Some(("📁 Criatura importada com sucesso!".to_string(), 0x166534));
                                needs_repaint = true;
                            }
                        } else {
                            unsafe {
                                MessageBoxW(hwnd, wide("Arquivo .bitmon inválido ou corrompido (CRC32 divergente).").as_ptr(), wide("Erro de Importação").as_ptr(), MB_OK | MB_ICONERROR);
                            }
                        }
                    }
                    needs_repaint = true;
                }
                _ => {}
            }
            return;
        }
    });

    if let Some((pet, path)) = update_main_companion {
        crate::set_active_companion(pet, path);
    }

    if needs_repaint {
        unsafe {
            InvalidateRect(hwnd, null(), 1);
        }
    }
}

// ---------------------------------------------------------------- Window Procedure

unsafe extern "system" fn farm_wndproc(hwnd: HWND, msg: u32, wp: WPARAM, lp: LPARAM) -> LRESULT {
    match msg {
        WM_PAINT => {
            paint_farm_window(hwnd);
            0
        }
        WM_LBUTTONDOWN => {
            let x = (lp & 0xFFFF) as i16 as i32;
            let y = ((lp >> 16) & 0xFFFF) as i16 as i32;
            handle_farm_click(hwnd, x, y);
            0
        }
        WM_CLOSE => {
            ShowWindow(hwnd, SW_HIDE);
            0
        }
        WM_DESTROY => {
            FARM_WIN.with(|w| *w.borrow_mut() = None);
            0
        }
        _ => DefWindowProcW(hwnd, msg, wp, lp),
    }
}

pub fn open_farm_window(parent: HWND) {
    if let Some(hwnd) = with_farm(|w| w.hwnd) {
        unsafe {
            ShowWindow(hwnd, SW_SHOW);
            SetForegroundWindow(hwnd);
            InvalidateRect(hwnd, null(), 1);
        }
        return;
    }

    unsafe {
        let hinst = GetModuleHandleW(null());
        let class_name = wide("BitmonFarmWindow");

        let mut wc: WNDCLASSW = std::mem::zeroed();
        wc.hInstance = hinst;
        wc.hCursor = LoadCursorW(null_mut(), IDC_ARROW);
        wc.lpfnWndProc = Some(farm_wndproc);
        wc.lpszClassName = class_name.as_ptr();
        wc.hbrBackground = (COLOR_WINDOW + 1) as HBRUSH;
        RegisterClassW(&wc);

        let hwnd = CreateWindowExW(
            0,
            class_name.as_ptr(),
            wide("🌾 Bitmon — Fazenda & Pasto Nativo").as_ptr(),
            WS_OVERLAPPED | WS_CAPTION | WS_SYSMENU | WS_MINIMIZEBOX,
            CW_USEDEFAULT,
            CW_USEDEFAULT,
            WIN_WIDTH,
            WIN_HEIGHT,
            parent,
            null_mut(),
            hinst,
            null(),
        );

        if !hwnd.is_null() {
            let farm = FarmState::scan_dir(".");
            let win = FarmWindow {
                hwnd,
                farm,
                selected_slot: 0,
                status_banner: None,
                parent_hwnd: parent,
            };
            FARM_WIN.with(|w| *w.borrow_mut() = Some(win));

            ShowWindow(hwnd, SW_SHOW);
            SetForegroundWindow(hwnd);
        }
    }
}
