use std::error::Error;

use dear_app::{
    AppConfig, Application, DockingConfig, RunError,
    imgui::{
        Condition, DockLayout, DockLayoutApply, DockNodeFlags, StyleVar, WindowClassDockNodeFlags,
        WindowFlags, WindowKey,
        sys::{ImGuiDockNodeFlags_NoDocking, ImGuiDockNodeFlags_NoTabBar},
    },
};

fn main() -> Result<(), Box<dyn Error>> {
    let config = AppConfig {
        docking: DockingConfig::application_managed(),
        ..Default::default()
    };
    dear_app::run(config, AppState::default())?;

    Ok(())
}

struct AppState {
    pub count: i32,
    pub open_count_win: bool,

    windows: Windows,
}

impl Default for AppState {
    fn default() -> Self {
        Self {
            count: Default::default(),
            open_count_win: Default::default(),
            windows: Windows::new(),
        }
    }
}

struct Windows {
    pub sidebar: WindowKey,
    pub main: WindowKey,
}

impl Windows {
    pub fn new() -> Self {
        Self {
            sidebar: WindowKey::new("sidebar", "sidebar").expect("valid window key"),
            main: WindowKey::new("main-view", "main view").expect("valid window key"),
        }
    }

    pub fn layout(&self) -> DockLayout {
        DockLayout::split(
            dear_app::imgui::DockSplit::Left,
            0.25,
            DockLayout::tabs([&self.sidebar]),
            DockLayout::tabs([&self.main]),
        )
    }
}

impl Application for AppState {
    fn frame(&mut self, ctx: &mut dear_app::FrameContext<'_>) -> Result<(), dear_app::RunError> {
        let ui = ctx.ui();

        let dock_flags = DockNodeFlags::from_bits_retain(
            ImGuiDockNodeFlags_NoDocking | ImGuiDockNodeFlags_NoTabBar,
        );
        let win_flags = WindowFlags::NO_MOVE
            | WindowFlags::NO_DECORATION
            | WindowFlags::NO_RESIZE
            | WindowFlags::NO_BRING_TO_FRONT_ON_FOCUS
            | WindowFlags::NO_TITLE_BAR;

        // Zero rounding/border and remove padding for a clean host window
        let rounding = ui.push_style_var(StyleVar::WindowRounding(0.0));
        let border = ui.push_style_var(StyleVar::WindowBorderSize(0.0));
        let padding = ui.push_style_var(StyleVar::WindowPadding([0.0, 0.0]));

        ui.dockspace()
            .main_viewport()
            .layout(&self.windows.layout(), DockLayoutApply::IfMissing)
            .flags(dock_flags)
            .build()
            .map_err(|e| RunError::application(dear_app::ApplicationStage::Frame, e))?;

        padding.end();
        border.end();
        rounding.end();

        ui.window(&self.windows.sidebar).flags(win_flags).build(|| {
            ui.menu_item("sidebar!!");
        });

        ui.window(&self.windows.main)
            // .size([360.0, 180.0], Condition::FirstUseEver)
            // .opened(&mut self.open_button_win)
            .flags(win_flags)
            .build(|| {
                if ui.button("increase") {
                    self.count += 1;
                }
                ui.checkbox("show count win", &mut self.open_count_win)
            });

        if self.open_count_win {
            ui.window("count")
                .size([360.0, 180.0], Condition::FirstUseEver)
                .position([20.0, 200.0], Condition::FirstUseEver)
                .opened(&mut self.open_count_win)
                .build(|| {
                    ui.text(self.count.to_string());
                });

            ui.window("count2")
                .size([360.0, 180.0], Condition::FirstUseEver)
                .position([200.0, 200.0], Condition::FirstUseEver)
                .opened(&mut self.open_count_win)
                .build(|| {
                    ui.text(self.count.to_string());
                });
        }

        Ok(())
    }
}
