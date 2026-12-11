use std::error::Error;

use dear_app::{
    AppConfig, DockingConfig,
    imgui::{Condition, Ui},
    run_ui,
};

fn main() -> Result<(), Box<dyn Error>> {
    let config = AppConfig {
        docking: DockingConfig::full_viewport(),
        ..Default::default()
    };
    let mut window = Window::new();

    run_ui(config, move |ui| window.render(ui))?;

    Ok(())
}

struct Window {
    pub count: i32,
    pub open_count_win: bool,
}

impl Window {
    pub fn new() -> Window {
        Window {
            count: 0,
            open_count_win: false,
        }
    }
    pub fn render(&mut self, ui: &Ui) {
        ui.window("manualcount-ng")
            .size([360.0, 180.0], Condition::FirstUseEver)
            // .opened(&mut self.open_button_win)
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
        }
    }
}
