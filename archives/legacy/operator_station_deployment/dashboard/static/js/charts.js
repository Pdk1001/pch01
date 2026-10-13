/**
 * Update line chart data
 * @param {Chart} chart - Chart.js instance
 * @param {Array} labels - New labels array
 * @param {Array} datasets - New datasets array
 */
function updateLineChart(chart, labels, datasets) {
    if (!chart) return;
    chart.data.labels = labels;
    datasets.forEach((dataset, index) => {
        if (chart.data.datasets[index]) {
            chart.data.datasets[index].data = dataset.data;
        }
    });
    chart.update('none');
}
// Chart Utility Functions for PCH01 Dashboard
// Created: January 19, 2026
// Provides helper functions for chart initialization and updates

/* ===========================
   Chart.js Utility Functions
   =========================== */

/**
 * Create a pie chart using Chart.js
 * @param {string} canvasId - ID of the canvas element
 * @param {Array} labels - Array of label strings
 * @param {Array} data - Array of numeric data values
 * @param {Array} colors - Array of color strings (hex or rgba)
 * @param {string} title - Chart title
 * @returns {Chart} Chart.js instance
 */
function createPieChart(canvasId, labels, data, colors, title) {
    const ctx = document.getElementById(canvasId);
    if (!ctx) {
        console.error(`Canvas element '${canvasId}' not found`);
        return null;
    }
    
    return new Chart(ctx.getContext('2d'), {
        type: 'pie',
        data: {
            labels: labels,
            datasets: [{
                data: data,
                backgroundColor: colors,
                borderWidth: 2,
                borderColor: '#FFFFFF'
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: {
                    position: 'bottom',
                    labels: {
                        padding: 15,
                        font: {
                            size: 12
                        }
                    }
                },
                title: {
                    display: true,
                    text: title,
                    font: {
                        size: 16,
                        weight: 'bold'
                    },
                    padding: {
                        bottom: 20
                    }
                },
                tooltip: {
                    callbacks: {
                        label: function(context) {
                            let label = context.label || '';
                            if (label) {
                                label += ': ';
                            }
                            const value = context.parsed;
                            const total = context.dataset.data.reduce((a, b) => a + b, 0);
                            const percentage = ((value / total) * 100).toFixed(1);
                            label += value.toLocaleString() + ' (' + percentage + '%)';
                            return label;
                        }
                    }
                }
            }
        }
    });
}

/**
 * Create a grouped bar chart using Chart.js
 * @param {string} canvasId - ID of the canvas element
 * @param {Array} labels - Array of label strings (x-axis)
 * @param {Array} datasets - Array of dataset objects {label, data, backgroundColor}
 * @param {string} title - Chart title
 * @param {string} yAxisLabel - Y-axis label
 * @returns {Chart} Chart.js instance
 */
function createBarChart(canvasId, labels, datasets, title, yAxisLabel) {
    const ctx = document.getElementById(canvasId);
    if (!ctx) {
        console.error(`Canvas element '${canvasId}' not found`);
        return null;
    }
    
    return new Chart(ctx.getContext('2d'), {
        type: 'bar',
        data: {
            labels: labels,
            datasets: datasets
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: {
                    position: 'top',
                    labels: {
                        padding: 15,
                        font: {
                            size: 12
                        }
                    }
                },
                title: {
                    display: true,
                    text: title,
                    font: {
                        size: 16,
                        weight: 'bold'
                    },
                    padding: {
                        bottom: 20
                    }
                },
                tooltip: {
                    callbacks: {
                        label: function(context) {
                            let label = context.dataset.label || '';
                            if (label) {
                                label += ': ';
                            }
                            label += context.parsed.y.toLocaleString();
                            return label;
                        }
                    }
                }
            },
            scales: {
                y: {
                    beginAtZero: true,
                    title: {
                        display: true,
                        text: yAxisLabel
                    },
                    ticks: {
                        callback: function(value) {
                            return value.toLocaleString();
                        }
                    }
                },
                x: {
                    title: {
                        display: false
                    }
                }
            }
        }
    });
}

/**
 * Create a line chart using Chart.js
 * @param {string} canvasId - ID of the canvas element
 * @param {Array} labels - Array of label strings (x-axis)
 * @param {Array} datasets - Array of dataset objects {label, data, borderColor, backgroundColor}
 * @param {string} title - Chart title
 * @param {string} yAxisLabel - Y-axis label
 * @returns {Chart} Chart.js instance
 */
function createLineChart(canvasId, labels, datasets, title, yAxisLabel) {
    const ctx = document.getElementById(canvasId);
    if (!ctx) {
        console.error(`Canvas element '${canvasId}' not found`);
        return null;
    }
    
    return new Chart(ctx.getContext('2d'), {
        type: 'line',
        data: {
            labels: labels,
            datasets: datasets
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: {
                    position: 'top',
                    labels: {
                        padding: 15,
                        font: {
                            size: 12
                        }
                    }
                },
                title: {
                    display: true,
                    text: title,
                    font: {
                        size: 16,
                        weight: 'bold'
                    },
                    padding: {
                        bottom: 20
                    }
                }
            },
            scales: {
                y: {
                    beginAtZero: true,
                    title: {
                        display: true,
                        text: yAxisLabel
                    },
                    ticks: {
                        callback: function(value) {
                            return value.toLocaleString();
                        }
                    }
                }
            }
        }
    });
}

/* ===========================
   ApexCharts Utility Functions
   =========================== */

/**
 * Create a radial gauge chart using ApexCharts
 * @param {string} elementId - ID of the container element
 * @param {number} value - Value to display (0-100)
 * @param {string} label - Label text
 * @param {Array} colors - Array of gradient colors
 * @returns {ApexCharts} ApexCharts instance
 */
function createGaugeChart(elementId, value, label, colors) {
    const element = document.getElementById(elementId);
    if (!element) {
        console.error(`Element '${elementId}' not found`);
        return null;
    }
    
    const options = {
        series: [value],
        chart: {
            type: 'radialBar',
            height: 220,
            sparkline: {
                enabled: false
            }
        },
        plotOptions: {
            radialBar: {
                startAngle: -135,
                endAngle: 135,
                hollow: {
                    size: '60%',
                    background: '#F8F9FA'
                },
                track: {
                    background: '#E7E7E7',
                    strokeWidth: '97%',
                    dropShadow: {
                        enabled: false
                    }
                },
                dataLabels: {
                    name: {
                        offsetY: -10,
                        show: true,
                        color: '#888',
                        fontSize: '13px'
                    },
                    value: {
                        formatter: function(val) {
                            return val.toFixed(1) + '%';
                        },
                        color: '#111',
                        fontSize: '30px',
                        fontWeight: 'bold',
                        show: true,
                        offsetY: 5
                    }
                }
            }
        },
        fill: {
            type: 'gradient',
            gradient: {
                shade: 'dark',
                type: 'horizontal',
                shadeIntensity: 0.5,
                gradientToColors: colors,
                inverseColors: true,
                opacityFrom: 1,
                opacityTo: 1,
                stops: [0, 100]
            }
        },
        stroke: {
            lineCap: 'round'
        },
        labels: [label],
        colors: [value < 50 ? '#DC3545' : value < 75 ? '#FDB813' : '#28A745']
    };
    
    const chart = new ApexCharts(element, options);
    chart.render();
    return chart;
}

/**
 * Create a heatmap chart using ApexCharts
 * @param {string} elementId - ID of the container element
 * @param {Array} series - Array of series objects {name, data}
 * @param {Array} categories - Array of category labels
 * @param {string} title - Chart title
 * @returns {ApexCharts} ApexCharts instance
 */
function createHeatmapChart(elementId, series, categories, title) {
    const element = document.getElementById(elementId);
    if (!element) {
        console.error(`Element '${elementId}' not found`);
        return null;
    }
    
    const options = {
        series: series,
        chart: {
            type: 'heatmap',
            height: 350,
            toolbar: {
                show: true,
                tools: {
                    download: true,
                    zoom: false,
                    zoomin: false,
                    zoomout: false,
                    pan: false,
                    reset: false
                }
            }
        },
        plotOptions: {
            heatmap: {
                shadeIntensity: 0.5,
                radius: 4,
                useFillColorAsStroke: false,
                colorScale: {
                    ranges: [
                        {
                            from: 0,
                            to: 50,
                            color: '#DC3545',
                            name: 'Low (0-50%)'
                        },
                        {
                            from: 51,
                            to: 75,
                            color: '#FDB813',
                            name: 'Medium (51-75%)'
                        },
                        {
                            from: 76,
                            to: 100,
                            color: '#28A745',
                            name: 'High (76-100%)'
                        }
                    ]
                }
            }
        },
        dataLabels: {
            enabled: true,
            formatter: function(val) {
                return val ? val.toFixed(0) + '%' : '';
            },
            style: {
                fontSize: '11px',
                fontWeight: 'bold',
                colors: ['#fff']
            }
        },
        xaxis: {
            type: 'category',
            categories: categories,
            labels: {
                style: {
                    fontSize: '11px'
                }
            }
        },
        title: {
            text: title,
            align: 'center',
            style: {
                fontSize: '16px',
                fontWeight: 'bold'
            }
        },
        tooltip: {
            y: {
                formatter: function(val) {
                    return val ? val.toFixed(1) + '% Efficiency' : 'No Data';
                }
            }
        },
        legend: {
            show: true,
            position: 'bottom'
        }
    };
    
    const chart = new ApexCharts(element, options);
    chart.render();
    return chart;
}

/* ===========================
   Data Update Functions
   =========================== */

/**
 * Update pie chart data
 * @param {Chart} chart - Chart.js instance
 * @param {Array} newData - New data array
 */
function updatePieChart(chart, newData) {
    if (!chart) return;
    chart.data.datasets[0].data = newData;
    chart.update('none'); // 'none' = no animation for performance
}

/**
 * Update bar chart data
 * @param {Chart} chart - Chart.js instance
 * @param {Array} labels - New labels array
 * @param {Array} datasets - New datasets array
 */
function updateBarChart(chart, labels, datasets) {
    if (!chart) return;
    chart.data.labels = labels;
    datasets.forEach((dataset, index) => {
        if (chart.data.datasets[index]) {
            chart.data.datasets[index].data = dataset.data;
        }
    });
    chart.update('none');
}

/**
 * Update gauge chart value
 * @param {ApexCharts} chart - ApexCharts instance
 * @param {number} newValue - New value (0-100)
 */
function updateGaugeChart(chart, newValue) {
    if (!chart) return;
    chart.updateSeries([newValue]);
}

/**
 * Update heatmap chart data
 * @param {ApexCharts} chart - ApexCharts instance
 * @param {Array} newSeries - New series data
 */
function updateHeatmapChart(chart, newSeries) {
    if (!chart) return;
    chart.updateSeries(newSeries);
}

/* ===========================
   Helper Functions
   =========================== */

/**
 * Format date for chart labels
 * @param {string} dateString - ISO date string
 * @returns {string} Formatted date (e.g., "Jan 19")
 */
function formatChartDate(dateString) {
    const date = new Date(dateString);
    const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
    return months[date.getMonth()] + ' ' + date.getDate();
}

/**
 * Calculate efficiency percentage
 * @param {number} runtime - Runtime in seconds
 * @param {number} downtime - Downtime in seconds
 * @returns {number} Efficiency percentage
 */
function calculateEfficiency(runtime, downtime) {
    const total = runtime + downtime;
    if (total === 0) return 0;
    return ((runtime / total) * 100);
}

/**
 * Show chart loading state
 * @param {string} containerId - Container element ID
 */
function showChartLoading(containerId) {
    const container = document.getElementById(containerId);
    if (!container) return;
    container.innerHTML = '<div class="chart-loading">Loading chart data...</div>';
}

/**
 * Show chart error state
 * @param {string} containerId - Container element ID
 * @param {string} errorMessage - Error message to display
 */
function showChartError(containerId, errorMessage) {
    const container = document.getElementById(containerId);
    if (!container) return;
    container.innerHTML = `<div class="chart-error">${errorMessage}</div>`;
}

/**
 * Show chart no data state
 * @param {string} containerId - Container element ID
 */
function showChartNoData(containerId) {
    const container = document.getElementById(containerId);
    if (!container) return;
    container.innerHTML = '<div class="chart-no-data">No data available</div>';
}

/**
 * Destroy chart instance safely
 * @param {Chart|ApexCharts} chart - Chart instance to destroy
 */
function destroyChart(chart) {
    if (!chart) return;
    
    try {
        if (chart.destroy) {
            chart.destroy(); // Chart.js
        } else if (chart.destroy) {
            chart.destroy(); // ApexCharts
        }
    } catch (error) {
        console.warn('Error destroying chart:', error);
    }
}

/* ===========================
   Export Functions
   =========================== */

// Make functions available globally
window.ChartUtils = {
    // Chart.js functions
    createPieChart,
    createBarChart,
    createLineChart,
    updatePieChart,
    updateBarChart,
    
    // ApexCharts functions
    createGaugeChart,
    createHeatmapChart,
    updateGaugeChart,
    updateHeatmapChart,
    
    // Helper functions
    formatChartDate,
    calculateEfficiency,
    showChartLoading,
    showChartError,
    showChartNoData,
    destroyChart
};

console.log('✓ Chart utilities loaded successfully');
