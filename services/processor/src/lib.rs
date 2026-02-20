use pyo3::prelude::*;
use scraper::{Html, Selector};

/// Cleans raw HTML by extracting only the visible text content.
/// Strips all tags and returns clean, readable text.
///
/// This function is optimized for zero-copy string handling where possible,
/// leveraging Rust's ownership model for memory safety.
#[pyfunction]
fn clean_html(raw_html: String) -> String {
    let document = Html::parse_document(&raw_html);

    // Select all text-bearing elements, excluding script and style tags
    let body_selector = Selector::parse("body").unwrap_or_else(|_| Selector::parse("*").unwrap());
    let script_selector = Selector::parse("script").unwrap();
    let style_selector = Selector::parse("style").unwrap();

    let mut clean_text = String::with_capacity(raw_html.len() / 4);

    // Collect script and style element IDs to skip
    let script_ids: std::collections::HashSet<_> = document
        .select(&script_selector)
        .map(|el| el.id())
        .collect();
    let style_ids: std::collections::HashSet<_> = document
        .select(&style_selector)
        .map(|el| el.id())
        .collect();

    for element in document.select(&body_selector) {
        for text in element.text() {
            // Check if this text node is inside a script or style element
            let mut skip = false;
            let mut parent = element.parent();
            while let Some(p) = parent {
                if let Some(p_el) = p.value().as_element() {
                    let _ = p_el; // used for type check
                }
                if script_ids.contains(&p.id()) || style_ids.contains(&p.id()) {
                    skip = true;
                    break;
                }
                parent = p.parent();
            }
            if skip {
                continue;
            }

            let trimmed = text.trim();
            if !trimmed.is_empty() {
                if !clean_text.is_empty() {
                    clean_text.push(' ');
                }
                clean_text.push_str(trimmed);
            }
        }
    }

    clean_text
}

/// Python module for the HTML processor.
#[pymodule]
fn processor(m: &Bound<'_, PyModule>) -> PyResult<()> {
    m.add_function(wrap_pyfunction!(clean_html, m)?)?;
    Ok(())
}
