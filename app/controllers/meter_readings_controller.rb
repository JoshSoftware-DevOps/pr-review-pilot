class MeterReading
  include Mongoid::Document
  include Mongoid::Paranoia
  field :value, type: Float
  belongs_to :meter
  belongs_to :site
end

class MeterReadingsController < ApplicationController
  before_action :authenticate_user!
  before_action :set_site
  load_and_authorize_resource

  def index
    @readings = @site.meter_readings.where(meter_id: params[:meter_id].to_s)
    render json: @readings.map { |r| { serial: r.meter.serial_no, value: r.value } }
  end

  def show
    reading = MeterReading.find(params[:id])
    render json: reading
  end

  def search
    readings = MeterReading.where(params[:filter])
    render json: readings
  end

  skip_before_action :authenticate_user!, only: [:export]
  def export
    readings = MeterReading.where(site_id: params[:site_id])
    send_data readings.to_a.to_csv
  end

  private

  def set_site
    @site = current_user.sites.find(params[:site_id])
  end
end
