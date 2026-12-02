use std::ptr::null_mut;
use windows_sys::Win32::Foundation::*;
use windows_sys::Win32::UI::Shell::*;
use windows_sys::Win32::UI::WindowsAndMessaging::*;

pub const WM_TRAY_CALLBACK: u32 = WM_USER + 100;
const TRAY_ID: u32 = 1;

pub struct TrayIcon {
    hwnd: HWND,
    added: bool,
}

impl TrayIcon {
    pub fn new(hwnd: HWND, icon: HICON, tooltip: &str) -> Self {
        let mut tray = TrayIcon { hwnd, added: false };
        tray.init(icon, tooltip);
        tray
    }

    fn init(&mut self, icon: HICON, tooltip: &str) {
        unsafe {
            let mut nid: NOTIFYICONDATAW = std::mem::zeroed();
            nid.cbSize = std::mem::size_of::<NOTIFYICONDATAW>() as u32;
            nid.hWnd = self.hwnd;
            nid.uID = TRAY_ID;
            nid.uFlags = NIF_MESSAGE | NIF_ICON | NIF_TIP;
            nid.uCallbackMessage = WM_TRAY_CALLBACK;
            nid.hIcon = if icon.is_null() {
                LoadIconW(null_mut(), IDI_APPLICATION)
            } else {
                icon
            };

            let utf16: Vec<u16> = tooltip.encode_utf16().chain(Some(0)).collect();
            let copy_len = utf16.len().min(nid.szTip.len());
            nid.szTip[..copy_len].copy_from_slice(&utf16[..copy_len]);

            if Shell_NotifyIconW(NIM_ADD, &nid) != 0 {
                self.added = true;
            }
        }
    }

    pub fn update_tooltip(&self, tooltip: &str) {
        if !self.added {
            return;
        }
        unsafe {
            let mut nid: NOTIFYICONDATAW = std::mem::zeroed();
            nid.cbSize = std::mem::size_of::<NOTIFYICONDATAW>() as u32;
            nid.hWnd = self.hwnd;
            nid.uID = TRAY_ID;
            nid.uFlags = NIF_TIP;

            let utf16: Vec<u16> = tooltip.encode_utf16().chain(Some(0)).collect();
            let copy_len = utf16.len().min(nid.szTip.len());
            nid.szTip[..copy_len].copy_from_slice(&utf16[..copy_len]);

            Shell_NotifyIconW(NIM_MODIFY, &nid);
        }
    }

    pub fn notify(&self, title: &str, message: &str) {
        if !self.added {
            return;
        }
        unsafe {
            let mut nid: NOTIFYICONDATAW = std::mem::zeroed();
            nid.cbSize = std::mem::size_of::<NOTIFYICONDATAW>() as u32;
            nid.hWnd = self.hwnd;
            nid.uID = TRAY_ID;
            nid.uFlags = NIF_INFO;
            nid.dwInfoFlags = NIIF_INFO;

            let t_utf16: Vec<u16> = title.encode_utf16().chain(Some(0)).collect();
            let t_len = t_utf16.len().min(nid.szInfoTitle.len());
            nid.szInfoTitle[..t_len].copy_from_slice(&t_utf16[..t_len]);

            let m_utf16: Vec<u16> = message.encode_utf16().chain(Some(0)).collect();
            let m_len = m_utf16.len().min(nid.szInfo.len());
            nid.szInfo[..m_len].copy_from_slice(&m_utf16[..m_len]);

            Shell_NotifyIconW(NIM_MODIFY, &nid);
        }
    }

    pub fn remove(&mut self) {
        if self.added {
            unsafe {
                let mut nid: NOTIFYICONDATAW = std::mem::zeroed();
                nid.cbSize = std::mem::size_of::<NOTIFYICONDATAW>() as u32;
                nid.hWnd = self.hwnd;
                nid.uID = TRAY_ID;
                Shell_NotifyIconW(NIM_DELETE, &nid);
            }
            self.added = false;
        }
    }
}

impl Drop for TrayIcon {
    fn drop(&mut self) {
        self.remove();
    }
}
