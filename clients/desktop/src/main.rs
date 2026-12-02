#![windows_subsystem = "windows"]

mod bitmon;
mod discovery;
mod farm;
mod farm_window;
mod http_server;
mod qrcode_window;
mod relay;
mod sprites;
mod tray;

use bitmon::Bitmon;
use sprites::*;
use tray::*;

use std::cell::RefCell;
use std::env;
use std::path::PathBuf;
use std::ptr::{null, null_mut};
use std::sync::atomic::Ordering::Relaxed;
use windows_sys::Win32::Foundation::*;
use windows_sys::Win32::Graphics::Gdi::*;
use windows_sys::Win32::System::LibraryLoader::GetModuleHandleW;
use windows_sys::Win32::System::Threading::CreateMutexW;
use windows_sys::Win32::UI::HiDpi::*;
use windows_sys::Win32::UI::Input::KeyboardAndMouse::{ReleaseCapture, SetCapture};
use windows_sys::Win32::UI::Shell::*;
use windows_sys::Win32::UI::WindowsAndMessaging::*;

const LW: i32 = 36;
const LH: i32 = 28;

const CMD_FEED: usize = 2001;
const CMD_PLAY: usize = 2002;
const CMD_SLEEP: usize = 2003;
const CMD_PORTAL: usize = 2004;
const CMD_TOGGLE_VISIBLE: usize = 2005;
const CMD_QUIT: usize = 2006;
const CMD_FARM: usize = 2007;
const CMD_SHARE_APK: usize = 2008;

pub const WM_BITMON_CHECKIN: u32 = WM_USER + 201;

pub fn set_active_companion(pet: Bitmon, path: PathBuf) {
    with_app(|a| {
        a.pet = pet;
        a.file_path = path;
        a.save();
        if a.pet.is_in_transit() {
            a.visible = false;
            unsafe { ShowWindow(a.hwnd, SW_HIDE); }
            let tooltip = format!("Bitmon: {} | ✈️ Em Viagem no Celular", a.pet.name);
            a.tray.update_tooltip(&tooltip);
        } else {
            a.visible = true;
            unsafe { ShowWindow(a.hwnd, SW_SHOW); }
            let sat = a.satiety();
            let tooltip = format!("Bitmon: {} (Nv. {}) | Alimentado: {}%", a.pet.name, a.pet.level, sat);
            a.tray.update_tooltip(&tooltip);
            a.render();
        }
    });
}

struct App {
    hwnd: HWND,
    canvas: Surface,
    pet: Bitmon,
    file_path: PathBuf,
    tray: TrayIcon,
    x: f32,
    y: f32,
    vy: f32,
    dir: i32,
    grounded: bool,
    held: Option<(i32, i32, i32, i32)>,
    dragged: bool,
    frame: u32,
    visible: bool,
    asleep: bool,
    active_bubble: Option<Sprite>,
    bubble_until_frame: u32,
    next_wander_frame: u32,
    is_walking: bool,
    last_hunger_check: u32,
    notified_hunger: bool,
}

thread_local! {
    static APP: RefCell<Option<App>> = const { RefCell::new(None) };
}

fn with_app<R>(f: impl FnOnce(&mut App) -> R) -> Option<R> {
    APP.with(|a| a.try_borrow_mut().ok().and_then(|mut a| a.as_mut().map(f)))
}

fn wide(s: &str) -> Vec<u16> {
    s.encode_utf16().chain(Some(0)).collect()
}

fn cursor() -> POINT {
    let mut p = POINT { x: 0, y: 0 };
    unsafe { GetCursorPos(&mut p) };
    p
}

fn work_area(hwnd: HWND) -> RECT {
    unsafe {
        let mut mi: MONITORINFO = std::mem::zeroed();
        mi.cbSize = std::mem::size_of::<MONITORINFO>() as u32;
        let mon = MonitorFromWindow(hwnd, MONITOR_DEFAULTTONEAREST);
        if GetMonitorInfoW(mon, &mut mi) != 0 {
            return mi.rcWork;
        }
        let mut r: RECT = std::mem::zeroed();
        SystemParametersInfoW(SPI_GETWORKAREA, 0, &mut r as *mut RECT as *mut _, 0);
        r
    }
}

impl App {
    fn satiety(&self) -> u8 {
        100u8.saturating_sub(self.pet.hunger)
    }

    fn new(hwnd: HWND, pet: Bitmon, file_path: PathBuf) -> Option<Self> {
        let canvas = Surface::new(LW, LH)?;
        let sat = 100u8.saturating_sub(pet.hunger);
        let is_transit = pet.is_in_transit();
        let tooltip = if is_transit {
            format!("Bitmon: {} | ✈️ Em Viagem no Celular", pet.name)
        } else {
            format!("Bitmon: {} (Nv. {}) | Alimentado: {}%", pet.name, pet.level, sat)
        };
        let tray = TrayIcon::new(hwnd, null_mut(), &tooltip);

        if is_transit {
            unsafe { ShowWindow(hwnd, SW_HIDE); }
        }

        let wa = work_area(hwnd);
        let start_x = (wa.left + (wa.right - wa.left) / 2) as f32;
        let start_y = (wa.bottom - (LH * scale())) as f32;

        Some(App {
            hwnd,
            canvas,
            pet,
            file_path,
            tray,
            x: start_x,
            y: start_y,
            vy: 0.0,
            dir: 1,
            grounded: true,
            held: None,
            dragged: false,
            frame: 0,
            visible: !is_transit,
            asleep: false,
            active_bubble: None,
            bubble_until_frame: 0,
            next_wander_frame: 30,
            is_walking: false,
            last_hunger_check: 0,
            notified_hunger: false,
        })
    }

    fn save(&mut self) {
        let _ = self.pet.save_to_file(&self.file_path);
        let tip = format!(
            "Bitmon: {} (Nv. {}) | Alimentado: {}% | Energia: {}%",
            self.pet.name,
            self.pet.level,
            self.satiety(),
            self.pet.energy
        );
        self.tray.update_tooltip(&tip);
    }

    fn show_bubble(&mut self, icon: Sprite, duration_ticks: u32) {
        self.active_bubble = Some(icon);
        self.bubble_until_frame = self.frame + duration_ticks;
    }

    fn feed(&mut self) {
        if self.pet.is_in_transit() {
            self.tray.notify(
                &format!("✈️ {} está em viagem!", self.pet.name),
                "O Bitmon está no celular no momento. Cuide dele pelo aplicativo ou faça o check-in de volta para o PC.",
            );
            return;
        }
        self.pet.feed(25);
        self.show_bubble(MEAT, 25);
        self.save();
    }

    fn play(&mut self) {
        if self.pet.is_in_transit() {
            self.tray.notify(
                &format!("✈️ {} está em viagem!", self.pet.name),
                "O Bitmon está no celular no momento. Cuide dele pelo aplicativo ou faça o check-in de volta para o PC.",
            );
            return;
        }
        self.pet.play();
        self.show_bubble(STAR, 25);
        self.save();
    }

    fn toggle_sleep(&mut self) {
        if self.pet.is_in_transit() {
            self.tray.notify(
                &format!("✈️ {} está em viagem!", self.pet.name),
                "O Bitmon está no celular no momento. Cuide dele pelo aplicativo ou faça o check-in de volta para o PC.",
            );
            return;
        }
        self.asleep = !self.asleep;
        if self.asleep {
            self.show_bubble(ZZZ, 30);
        } else {
            self.pet.rest(30);
            self.show_bubble(HEART, 20);
            self.save();
        }
    }

    fn poke(&mut self) {
        if self.pet.is_in_transit() {
            return;
        }
        if self.asleep {
            self.toggle_sleep();
        } else {
            self.pet.pet();
            self.show_bubble(HEART, 20);
            self.save();
        }
    }

    fn tick(&mut self) {
        if self.pet.is_in_transit() {
            if self.visible {
                self.visible = false;
                unsafe { ShowWindow(self.hwnd, SW_HIDE); }
            }
            return;
        }

        self.frame = self.frame.wrapping_add(1);

        if self.frame >= self.bubble_until_frame {
            self.active_bubble = None;
        }

        let wa = work_area(self.hwnd);
        let floor = (wa.bottom - (LH * scale())) as f32;
        let left_bound = wa.left as f32;
        let right_bound = (wa.right - (LW * scale())) as f32;

        // Fome aumenta com o tempo (+1 a cada 600 ticks = ~60s)
        if self.frame.wrapping_sub(self.last_hunger_check) >= 600 {
            self.last_hunger_check = self.frame;
            if self.pet.hunger < 100 {
                self.pet.hunger = (self.pet.hunger + 1).min(100);
                self.save();
            }
            if self.pet.hunger >= 80 && !self.notified_hunger {
                self.tray.notify(
                    &format!("{} está faminto!", self.pet.name),
                    "Seu Bitmon precisa ser alimentado no desktop ou portal web.",
                );
                self.notified_hunger = true;
            } else if self.pet.hunger < 60 {
                self.notified_hunger = false;
            }
        }

        // Physics when not held
        if self.held.is_none() {
            if self.y < floor {
                self.vy += 1.5 * (scale() as f32 / 4.0);
                self.y += self.vy;
                if self.y >= floor {
                    self.y = floor;
                    self.vy = 0.0;
                    self.grounded = true;
                } else {
                    self.grounded = false;
                }
            } else {
                self.y = floor;
                self.vy = 0.0;
                self.grounded = true;
            }

            // Autonomous movement (Shimeji AI)
            if self.grounded && !self.asleep {
                if self.frame >= self.next_wander_frame {
                    // Decide next state
                    let r = (self.frame * 17 + (self.x as u32)) % 100;
                    if r < 40 {
                        // Walk left or right
                        self.is_walking = true;
                        self.dir = if r < 20 { -1 } else { 1 };
                        self.next_wander_frame = self.frame + 30 + (r % 30);
                    } else {
                        // Idle
                        self.is_walking = false;
                        self.next_wander_frame = self.frame + 20 + (r % 40);
                    }
                }

                if self.is_walking {
                    let speed = 1.8 * (scale() as f32 / 4.0);
                    self.x += (self.dir as f32) * speed;
                    if self.x <= left_bound {
                        self.x = left_bound;
                        self.dir = 1;
                    } else if self.x >= right_bound {
                        self.x = right_bound;
                        self.dir = -1;
                    }
                }
            }
        }

        if self.visible {
            self.render();
        }
    }

    fn render(&mut self) {
        if !self.visible || self.pet.is_in_transit() {
            unsafe { ShowWindow(self.hwnd, SW_HIDE); }
            return;
        }

        self.canvas.clear();
        let f = self.frame;
        let pal = palette_for_species(self.pet.species_id);

        let spr = if self.asleep {
            DRACO_SLEEP
        } else if self.is_walking || self.held.is_some() {
            if (f / 4) % 2 == 0 {
                DRACO_IDLE_1
            } else {
                DRACO_IDLE_2
            }
        } else {
            if (f / 10) % 2 == 0 {
                DRACO_IDLE_1
            } else {
                DRACO_IDLE_2
            }
        };

        let mirror = self.dir < 0;
        self.canvas.blit_standing(spr, 0, 0, mirror, pal, self.asleep);

        // Display speech bubble
        let icon = if let Some(b) = self.active_bubble {
            Some(b)
        } else if self.asleep {
            Some(ZZZ)
        } else if self.pet.hunger >= 80 && (f % 50 < 15) {
            // Se estiver com muita fome, pede carne calmamente
            Some(MEAT)
        } else if self.pet.energy < 20 && (f % 50 < 15) {
            // Se estiver muito cansado, pede descanso
            Some(ZZZ)
        } else {
            None
        };

        if let Some(i) = icon {
            let bob = if self.asleep { ((f / 8) % 2) as i32 } else { 0 };
            self.canvas.bubble(i, bob);
        }

        self.canvas.present(self.hwnd, self.x as i32, self.y as i32);
    }
}

fn show_context_menu(hwnd: HWND) {
    let (name, level, xp, hunger, energy, happiness, asleep, visible, is_transit) = match with_app(|a| {
        (
            a.pet.name.clone(),
            a.pet.level,
            a.pet.xp,
            a.pet.hunger,
            a.pet.energy,
            a.pet.happiness,
            a.asleep,
            a.visible,
            a.pet.is_in_transit(),
        )
    }) {
        Some(v) => v,
        None => return,
    };

    unsafe {
        let m = CreatePopupMenu();
        let header = if is_transit {
            format!("🐲 {} (Nv. {}) - ✈️ Em Viagem no Celular", name, level)
        } else {
            format!("🐲 {} (Nv. {} | XP: {})", name, level, xp)
        };
        AppendMenuW(m, MF_STRING | MF_GRAYED, 0, wide(&header).as_ptr());

        if is_transit {
            AppendMenuW(m, MF_STRING | MF_GRAYED, 0, wide("📱 Mascote ativo no celular (Cuidados desabilitados no PC)").as_ptr());
        } else {
            let sat = 100u8.saturating_sub(hunger);
            let stats = format!("🥩 Alimentado: {}%  ⚡ Energia: {}%  💖 Feliz: {}%", sat, energy, happiness);
            AppendMenuW(m, MF_STRING | MF_GRAYED, 0, wide(&stats).as_ptr());
        }
        AppendMenuW(m, MF_SEPARATOR, 0, null());

        let care_flag = if is_transit { MF_STRING | MF_GRAYED } else { MF_STRING };
        AppendMenuW(m, care_flag, CMD_FEED, wide("🍖 Alimentar").as_ptr());
        AppendMenuW(m, care_flag, CMD_PLAY, wide("⭐ Brincar (+15 Feliz, -5 Energia)").as_ptr());
        let sleep_txt = if asleep { "☀️ Acordar" } else { "🌙 Dormir / Descansar" };
        AppendMenuW(m, care_flag, CMD_SLEEP, wide(sleep_txt).as_ptr());

        AppendMenuW(m, MF_SEPARATOR, 0, null());
        AppendMenuW(m, MF_STRING, CMD_FARM, wide("🌾 Abrir Fazenda Nativa (Pasto & Nuvem)").as_ptr());
        AppendMenuW(m, MF_STRING, CMD_PORTAL, wide("🌐 Abrir Fazenda Web (http://localhost:8081)").as_ptr());
        AppendMenuW(m, MF_STRING, CMD_SHARE_APK, wide("📱 Compartilhar App Android (Link & QR Code)...").as_ptr());
        let vis_txt = if visible { "👁️ Ocultar Pet na Tela (fica no Tray)" } else { "👁️ Mostrar Pet na Área de Trabalho" };
        let vis_flag = if is_transit { MF_STRING | MF_GRAYED } else { MF_STRING };
        AppendMenuW(m, vis_flag, CMD_TOGGLE_VISIBLE, wide(vis_txt).as_ptr());

        AppendMenuW(m, MF_SEPARATOR, 0, null());
        AppendMenuW(m, MF_STRING, CMD_QUIT, wide("❌ Sair do Bitmon Desktop").as_ptr());

        let pt = cursor();
        let prev = GetForegroundWindow();
        SetForegroundWindow(hwnd);
        let cmd = TrackPopupMenu(m, TPM_RETURNCMD | TPM_RIGHTBUTTON | TPM_NONOTIFY, pt.x, pt.y, 0, hwnd, null());
        DestroyMenu(m);
        PostMessageW(hwnd, WM_NULL, 0, 0);
        if !prev.is_null() && prev != hwnd {
            SetForegroundWindow(prev);
        }

        match cmd as usize {
            CMD_FEED => with_app(|a| a.feed()),
            CMD_PLAY => with_app(|a| a.play()),
            CMD_SLEEP => with_app(|a| a.toggle_sleep()),
            CMD_FARM => {
                farm_window::open_farm_window(hwnd);
                Some(())
            }
            CMD_PORTAL => {
                ShellExecuteW(
                    hwnd,
                    wide("open").as_ptr(),
                    wide("http://127.0.0.1:8081").as_ptr(),
                    null(),
                    null(),
                    SW_SHOWNORMAL,
                );
                Some(())
            }
            CMD_SHARE_APK => {
                let ip = crate::http_server::get_local_lan_ip();
                let url = format!("http://{}:8081/bitmon.apk", ip);
                crate::farm_window::copy_to_clipboard(hwnd, &url);
                with_app(|a| {
                    a.tray.notify(
                        "📱 Link do APK Android Copiado!",
                        &format!("O link {} foi copiado. Abra no celular ou escaneie o QR Code.", url),
                    );
                });
                crate::qrcode_window::show_apk_qrcode_dialog(hwnd, &url);
                Some(())
            }
            CMD_TOGGLE_VISIBLE => with_app(|a| {
                if a.pet.is_in_transit() {
                    a.visible = false;
                    ShowWindow(a.hwnd, SW_HIDE);
                    a.tray.notify(
                        &format!("✈️ {} está em viagem", a.pet.name),
                        "Este Bitmon está atualmente no celular. Traga-o de volta para exibi-lo na tela.",
                    );
                    return;
                }
                a.visible = !a.visible;
                if a.visible {
                    ShowWindow(a.hwnd, SW_SHOWNOACTIVATE);
                    a.render();
                } else {
                    ShowWindow(a.hwnd, SW_HIDE);
                }
            }),
            CMD_QUIT => {
                DestroyWindow(hwnd);
                Some(())
            }
            _ => None,
        };
    }
}

unsafe extern "system" fn wndproc(hwnd: HWND, msg: u32, wp: WPARAM, lp: LPARAM) -> LRESULT {
    match msg {
        WM_BITMON_CHECKIN => {
            with_app(|a| {
                if let Ok(pet) = Bitmon::load_from_file(&a.file_path) {
                    a.pet = pet;
                    if a.pet.is_in_transit() {
                        a.visible = false;
                        ShowWindow(hwnd, SW_HIDE);
                        let tooltip = format!("Bitmon: {} | ✈️ Em Viagem no Celular", a.pet.name);
                        a.tray.update_tooltip(&tooltip);
                        a.tray.notify(
                            &format!("🎒 {} foi para o celular!", a.pet.name),
                            "O Bitmon foi transportado para o celular com sucesso e saiu da tela do PC.",
                        );
                    } else {
                        a.visible = true;
                        ShowWindow(hwnd, SW_SHOW);
                        let sat = a.satiety();
                        let tooltip = format!("Bitmon: {} (Nv. {}) | Alimentado: {}%", a.pet.name, a.pet.level, sat);
                        a.tray.update_tooltip(&tooltip);
                        a.render();
                        a.tray.notify(
                            &format!("🎉 {} retornou ao PC!", a.pet.name),
                            "O Bitmon foi devolvido com sucesso pelo celular e está de volta na sua tela!",
                        );
                    }
                }
            });
            farm_window::refresh_farm_window();
            0
        }
        WM_TIMER => {
            with_app(|a| a.tick());
            0
        }
        WM_MOUSEACTIVATE => MA_NOACTIVATE as LRESULT,
        WM_LBUTTONDOWN => {
            let c = cursor();
            with_app(|a| {
                a.held = Some((c.x - a.x as i32, c.y - a.y as i32, c.x, c.y));
                a.dragged = false;
            });
            SetCapture(hwnd);
            0
        }
        WM_MOUSEMOVE => {
            let c = cursor();
            with_app(|a| {
                if let Some((gx, gy, sx, sy)) = a.held {
                    if (c.x - sx).abs() + (c.y - sy).abs() > 4 {
                        a.dragged = true;
                    }
                    if a.dragged {
                        a.grounded = false;
                        a.vy = 0.0;
                        a.x = (c.x - gx) as f32;
                        a.y = (c.y - gy) as f32;
                        a.render();
                    }
                }
            });
            0
        }
        WM_LBUTTONUP => {
            with_app(|a| {
                if a.held.take().is_some() && !a.dragged {
                    a.poke();
                }
            });
            ReleaseCapture();
            0
        }
        WM_CAPTURECHANGED => {
            with_app(|a| a.held = None);
            0
        }
        WM_RBUTTONUP => {
            show_context_menu(hwnd);
            0
        }
        WM_TRAY_CALLBACK => {
            let event = lp as u32;
            if event == WM_LBUTTONDBLCLK {
                farm_window::open_farm_window(hwnd);
            } else if event == WM_LBUTTONUP {
                with_app(|a| {
                    a.visible = !a.visible;
                    if a.visible {
                        ShowWindow(a.hwnd, SW_SHOWNOACTIVATE);
                        a.render();
                    } else {
                        ShowWindow(a.hwnd, SW_HIDE);
                    }
                });
            } else if event == WM_RBUTTONUP {
                show_context_menu(hwnd);
            }
            0
        }
        WM_DESTROY => {
            with_app(|a| {
                a.save();
                a.tray.remove();
            });
            PostQuitMessage(0);
            0
        }
        _ => DefWindowProcW(hwnd, msg, wp, lp),
    }
}

fn resolve_bitmon_path() -> PathBuf {
    if let Some(arg) = env::args().nth(1) {
        let p = PathBuf::from(arg);
        if p.exists() {
            return p;
        }
    }
    let local = PathBuf::from("draco.bitmon");
    if local.exists() {
        return local;
    }
    // Fallback: create default draco.bitmon
    let default_pet = Bitmon::new_default("Draco");
    let _ = default_pet.save_to_file(&local);
    local
}

fn main() {
    unsafe {
        CreateMutexW(null(), 1, wide("Local\\BitmonDesktop").as_ptr());
        if GetLastError() == ERROR_ALREADY_EXISTS {
            return;
        }

        SetProcessDpiAwarenessContext(DPI_AWARENESS_CONTEXT_SYSTEM_AWARE);
        let dpi = GetDpiForSystem();
        SCALE.store(((4 * dpi + 48) / 96).max(1) as i32, Relaxed);

        let hinst = GetModuleHandleW(null());
        let class_name = wide("BitmonDesktopShimeji");

        let mut wc: WNDCLASSW = std::mem::zeroed();
        wc.hInstance = hinst;
        wc.hCursor = LoadCursorW(null_mut(), IDC_HAND);
        wc.lpfnWndProc = Some(wndproc);
        wc.lpszClassName = class_name.as_ptr();
        RegisterClassW(&wc);

        let cw = LW * scale();
        let ch = LH * scale();

        let hwnd = CreateWindowExW(
            WS_EX_LAYERED | WS_EX_TOPMOST | WS_EX_TOOLWINDOW,
            class_name.as_ptr(),
            wide("Bitmon Shimeji").as_ptr(),
            WS_POPUP,
            0,
            0,
            cw,
            ch,
            null_mut(),
            null_mut(),
            hinst,
            null(),
        );

        if hwnd.is_null() {
            return;
        }

        let bitmon_path = resolve_bitmon_path();
        let pet = Bitmon::load_from_file(&bitmon_path).unwrap_or_else(|_| {
            Bitmon::new_default("Draco")
        });

        let is_transit = pet.is_in_transit();
        let app = App::new(hwnd, pet, bitmon_path.clone());
        if let Some(app) = app {
            APP.with(|cell| *cell.borrow_mut() = Some(app));
        } else {
            return;
        }

        let beacon_path = bitmon_path.clone();
        http_server::start_server(hwnd, 8081, bitmon_path);

        SetTimer(hwnd, 1, 100, None);
        if is_transit {
            ShowWindow(hwnd, SW_HIDE);
        } else {
            ShowWindow(hwnd, SW_SHOWNOACTIVATE);
            with_app(|a| a.render());
        }

        let running_beacon = std::sync::Arc::new(std::sync::atomic::AtomicBool::new(true));
        discovery::start_beacon(running_beacon, move || {
            if let Ok(pet) = Bitmon::load_from_file(&beacon_path) {
                if !pet.is_in_transit() {
                    return vec![pet.name];
                }
            }
            Vec::new()
        });

        let mut msg: MSG = std::mem::zeroed();
        while GetMessageW(&mut msg, null_mut(), 0, 0) > 0 {
            TranslateMessage(&msg);
            DispatchMessageW(&msg);
        }
    }
}
