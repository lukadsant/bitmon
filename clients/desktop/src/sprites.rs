// Pixel art sprites, palettes, and surface rendering for Bitmon Shimeji.
// Each sprite is a matrix of characters:
//   .  transparent
//   k  ink / dark outline
//   w  white
//   b  body colour (from species palette)
//   d  belly / secondary colour
//   a  accent colour
//   h  eye shine (white when awake, body when asleep)
//   e  eye dark (ink when awake, body when asleep)
//   p  pink cheeks
//   r  red
//   g  green
//   y  yellow
//   c  cyan

use std::ffi::c_void;
use std::ptr::null_mut;
use std::sync::atomic::{AtomicI32, Ordering::Relaxed};
use windows_sys::Win32::Foundation::*;
use windows_sys::Win32::Graphics::Gdi::*;
use windows_sys::Win32::UI::WindowsAndMessaging::*;

pub type Sprite = &'static [&'static str];

pub static SCALE: AtomicI32 = AtomicI32::new(4);
pub fn scale() -> i32 {
    SCALE.load(Relaxed)
}

pub const INK: u32 = 0xFF1A1A2E;
pub const WHITE: u32 = 0xFFFFFFFF;

#[derive(Clone, Copy)]
pub struct Pal {
    pub body: u32,
    pub belly: u32,
    pub accent: u32,
}

impl Default for Pal {
    fn default() -> Self {
        Self {
            body: 0xFF57CC99,  // emerald green
            belly: 0xFFFFD166, // warm yellow
            accent: 0xFF06D6A0, // neon mint
        }
    }
}

pub fn palette_for_species(species_id: u8) -> Pal {
    match species_id {
        1 => Pal { // Draco / CyberLizard (Green / Gold)
            body: 0xFF4ADE80,
            belly: 0xFFFEF08A,
            accent: 0xFF22C55E,
        },
        2 => Pal { // Aqua / Axolotl (Cyan / Ice / Pink)
            body: 0xFF38BDF8,
            belly: 0xFFBAE6FD,
            accent: 0xFFF472B6,
        },
        3 => Pal { // Volt / Spark (Electric Yellow / Orange)
            body: 0xFFFBBF24,
            belly: 0xFFFEF3C7,
            accent: 0xFFF97316,
        },
        _ => Pal { // Mystic / Shadow
            body: 0xFFA78BFA,
            belly: 0xFFDDD6FE,
            accent: 0xFF818CF8,
        },
    }
}

// ---------------------------------------------------------------- Draco Frames (16x16)

pub const DRACO_IDLE_1: Sprite = &[
    "................",
    "........kkkkk...",
    ".......kbbbbbk..",
    "......kbbbbhebk.",
    "......kbbbbkkbbk",
    "......kbbbbbbbbk",
    "......kbbbbkkkkk",
    "......kbbbbwwwk.",
    "..k..kbbbbkkkk..",
    ".kbk.kbbbbbbk...",
    ".kbbkbbddbbbbk..",
    "..kbbbbdddbkbk..",
    "...kbbbddbbkk...",
    "....kbbbbbbk....",
    "....kbk..kbk....",
    "....kkk..kkk....",
];

pub const DRACO_IDLE_2: Sprite = &[
    "................",
    "........kkkkk...",
    ".......kbbbbbk..",
    "......kbbbbhebk.",
    "......kbbbbkkbbk",
    "......kbbbbbbbbk",
    "......kbbbbkkkkk",
    "......kbbbbwwwk.",
    "..k..kbbbbkkkk..",
    ".kbk.kbbbbbbk...",
    ".kbbkbbddbbbbk..",
    "..kbbbbdddbkbk..",
    "...kbbbddbbkk...",
    "....kbbbbbbk....",
    ".....kbk.kbk....",
    ".....kkk.kkk....",
];

pub const DRACO_SLEEP: Sprite = &[
    "................",
    "................",
    "........kkkkk...",
    ".......kbbbbbk..",
    "......kbbbbbebk.",
    "......kbbbbkkbbk",
    "......kbbbbbbbbk",
    "......kbbbbkkkkk",
    "..k..kbbbbbbk...",
    ".kbk.kbbbbbbk...",
    ".kbbkbbddbbbbk..",
    "..kbbbbdddbkbk..",
    "...kbbbddbbkk...",
    "....kbbbbbbk....",
    "....kkkkkkkk....",
    "................",
];

// ---------------------------------------------------------------- Icons (7x7 & 8x8)

pub const MEAT: Sprite = &[
    "..kkk..",
    ".krwwk.",
    "krrrwwk",
    "krrrrrk",
    "krrrkk.",
    ".kwk...",
    "..k....",
];

pub const HEART: Sprite = &[
    ".kk.kk.",
    "krrkrk.",
    "krrrrrk",
    "krrrrrk",
    ".krrrk.",
    "..krk..",
    "...k...",
];

pub const STAR: Sprite = &[
    "...k...",
    "..kyk..",
    "kkyyykk",
    "kyyyyyk",
    ".kyyyk.",
    ".kykyk.",
    ".kk.kk.",
];

pub const ZZZ: Sprite = &[
    "yyyy...",
    "...y...",
    "..y....",
    ".yyyy..",
    "....yy.",
    "...y.y.",
    "....y..",
];

#[allow(dead_code)]
pub const BANG: Sprite = &[
    "...rr..",
    "...rr..",
    "...rr..",
    "...rr..",
    ".......",
    "...rr..",
    "...rr..",
];

// ---------------------------------------------------------------- Canvas / Surface

pub struct Surface {
    pub dc: HDC,
    pub bmp: HBITMAP,
    pub bits: *mut u32,
    pub lw: i32,
    pub lh: i32,
    pub cx: i32,
}

impl Surface {
    pub fn new(lw: i32, lh: i32) -> Option<Surface> {
        unsafe {
            let dc = CreateCompatibleDC(null_mut());
            let mut bmi: BITMAPINFO = std::mem::zeroed();
            bmi.bmiHeader.biSize = std::mem::size_of::<BITMAPINFOHEADER>() as u32;
            bmi.bmiHeader.biWidth = lw * scale();
            bmi.bmiHeader.biHeight = -lh * scale(); // top-down
            bmi.bmiHeader.biPlanes = 1;
            bmi.bmiHeader.biBitCount = 32;
            bmi.bmiHeader.biCompression = BI_RGB;
            let mut bits: *mut c_void = null_mut();
            let bmp = CreateDIBSection(dc, &bmi, DIB_RGB_COLORS, &mut bits, null_mut(), 0);
            if dc.is_null() || bmp.is_null() || bits.is_null() {
                if !dc.is_null() {
                    DeleteDC(dc);
                }
                return None;
            }
            SelectObject(dc, bmp);
            Some(Surface {
                dc,
                bmp,
                bits: bits as *mut u32,
                lw,
                lh,
                cx: lw / 2,
            })
        }
    }

    pub fn size(&self) -> (i32, i32) {
        (self.lw * scale(), self.lh * scale())
    }

    pub fn clear(&mut self) {
        let (w, h) = self.size();
        unsafe {
            std::slice::from_raw_parts_mut(self.bits, (w * h) as usize).fill(0);
        }
    }

    pub fn put(&mut self, lx: i32, ly: i32, color: u32) {
        if !(0..self.lw).contains(&lx) || !(0..self.lh).contains(&ly) {
            return;
        }
        let (w, h) = self.size();
        let s = scale();
        let buf = unsafe { std::slice::from_raw_parts_mut(self.bits, (w * h) as usize) };
        for y in ly * s..(ly + 1) * s {
            let row = (y * w) as usize;
            buf[row + (lx * s) as usize..row + ((lx + 1) * s) as usize].fill(color);
        }
    }

    pub fn blit(&mut self, spr: Sprite, ox: i32, oy: i32, mirror: bool, pal: Pal, asleep: bool) {
        let w = spr.iter().map(|r| r.len()).max().unwrap_or(0) as i32;
        for (ry, row) in spr.iter().enumerate() {
            for (rx, c) in row.bytes().enumerate() {
                let color = match c {
                    b'k' => INK,
                    b'w' => WHITE,
                    b'b' => pal.body,
                    b'd' => pal.belly,
                    b'a' => pal.accent,
                    b'p' => 0xFFFF8FA3,
                    b'h' => if asleep { pal.body } else { WHITE },
                    b'e' => if asleep { pal.body } else { INK },
                    b'r' => 0xFFEF4444,
                    b'g' => 0xFF22C55E,
                    b'y' => 0xFFEAB308,
                    b'c' => 0xFF06B6D4,
                    _ => continue,
                };
                let x = if mirror { w - 1 - rx as i32 } else { rx as i32 };
                self.put(ox + x, oy + ry as i32, color);
            }
        }
    }

    pub fn blit_standing(&mut self, spr: Sprite, dx: i32, dy: i32, mirror: bool, pal: Pal, asleep: bool) -> i32 {
        let w = spr.iter().map(|r| r.len()).max().unwrap_or(0) as i32;
        let bottom = spr.iter().rposition(|r| r.bytes().any(|c| c != b'.')).unwrap_or(0) as i32;
        let top = spr.iter().position(|r| r.bytes().any(|c| c != b'.')).unwrap_or(0) as i32;
        let oy = self.lh - 1 - bottom + dy;
        self.blit(spr, self.cx - w / 2 + dx, oy, mirror, pal, asleep);
        oy + top
    }

    pub fn bubble(&mut self, icon: Sprite, bob: i32) {
        let left = self.cx > self.lw / 2;
        let (bx, by) = (if left { 0 } else { self.lw - 11 }, bob);
        for y in 0..11 {
            for x in 0..11 {
                let corner = (x == 0 || x == 10) && (y == 0 || y == 10);
                let edge = x == 0 || x == 10 || y == 0 || y == 10;
                if !corner {
                    self.put(bx + x, by + y, if edge { INK } else { WHITE });
                }
            }
        }
        let (t0, t1) = if left { (bx + 8, bx + 9) } else { (bx + 2, bx + 1) };
        self.put(t0, by + 10, WHITE);
        self.put(t0, by + 11, INK);
        self.put(t1, by + 12, INK);
        let ih = icon.len() as i32;
        self.blit(icon, bx + 2, by + 1 + (9 - ih) / 2, false, Pal::default(), false);
    }

    pub fn present(&self, hwnd: HWND, x: i32, y: i32) {
        let (w, h) = self.size();
        unsafe {
            let pt = POINT { x, y };
            let size = SIZE { cx: w, cy: h };
            let src = POINT { x: 0, y: 0 };
            let blend = BLENDFUNCTION {
                BlendOp: AC_SRC_OVER as u8,
                BlendFlags: 0,
                SourceConstantAlpha: 255,
                AlphaFormat: AC_SRC_ALPHA as u8,
            };
            UpdateLayeredWindow(hwnd, null_mut(), &pt, &size, self.dc, &src, 0, &blend, ULW_ALPHA);
        }
    }
}

impl Drop for Surface {
    fn drop(&mut self) {
        unsafe {
            if !self.bmp.is_null() {
                DeleteObject(self.bmp);
            }
            if !self.dc.is_null() {
                DeleteDC(self.dc);
            }
        }
    }
}
