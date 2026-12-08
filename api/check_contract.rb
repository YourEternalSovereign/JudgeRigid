# frozen_string_literal: true

require 'yaml'

root = File.expand_path('..', __dir__)
spec = YAML.safe_load(File.read(File.join(__dir__, 'openapi.yaml')))
methods = %w[delete get head options patch post put trace]
documented = spec.fetch('paths').flat_map do |path, operations|
  (operations.keys & methods).map { |method| "#{method.upcase} #{path}" }
end

sources = Dir[File.join(root, 'backend/internal/httpapi/*.go')].reject { |path| path.end_with?('_test.go') }
sources << File.join(root, 'backend/cmd/api/main.go')
registered = sources.flat_map do |path|
  File.read(path).scan(/\b(?:HandleFunc|route)\("(\w+ \/[^"]+)"/).flatten
end
profile = File.read(File.join(root, 'backend/internal/httpapi/profile.go'))
images = profile.match(/for _, column := range \[\]string\{([^}]+)\}/)[1].scan(/"([^"]+)"/).flatten
image_routes, literal_routes = registered.partition { |route| route.end_with?(' /profile/') }
registered = literal_routes + image_routes.product(images).map(&:join)

errors = (registered - documented).map { |route| "Missing operation: #{route}" }
errors.concat((documented - registered).map { |route| "Operation has no handler: #{route}" })

operation_ids = spec.fetch('paths').values.flat_map do |path|
  path.select { |key, _| methods.include?(key) }.values.map { |operation| operation.fetch('operationId') }
end
errors.concat(operation_ids.group_by(&:itself).select { |_, ids| ids.size > 1 }.keys.map { |id| "Duplicate operationId: #{id}" })

def refs(node)
  case node
  when Hash
    node.fetch('$ref', '').start_with?('#/') ? [node['$ref']] : node.values.flat_map { |value| refs(value) }
  when Array
    node.flat_map { |item| refs(item) }
  else
    []
  end
end

refs(spec).uniq.each do |ref|
  pointer = ref.delete_prefix('#/').split('/').map { |part| part.gsub('~1', '/').gsub('~0', '~') }
  errors << "Unresolved reference: #{ref}" if spec.dig(*pointer).nil?
end

schemas = spec.fetch('components').fetch('schemas')
login = spec.dig('paths', '/sessions', 'post', 'requestBody', 'content', 'application/json', 'schema')
payloads = {
  'httpapi/accounts.go' => { 'loginRequest' => login },
  'httpapi/profile.go' => { 'userProfile' => schemas.fetch('Profile') },
  'postgres/accounts.go' => { 'Session' => schemas.fetch('Session') },
  'postgres/results.go' => {
    'SubmissionStatus' => schemas.fetch('SubmissionStatus'),
    'SubmissionResult' => schemas.dig('SubmissionResult', 'allOf', 1),
    'SubmissionTestResult' => schemas.fetch('SubmissionTestResult')
  }
}
payloads.each do |file, types|
  source = File.read(File.join(root, 'backend/internal', file))
  types.each do |name, schema|
    fields = source[/^type #{name} struct \{\s*\n(.*?)^\}/m, 1]
    abort "Cannot find Go struct: #{file}:#{name}" unless fields

    properties = fields.scan(/json:"([^",]+)(,omitempty)?"/)
    required = properties.select { |_, optional| optional.nil? }.map(&:first)
    if properties.map(&:first).sort != schema.fetch('properties').keys.sort ||
       required.sort != schema.fetch('required').sort
      errors << "JSON fields differ from OpenAPI: #{file}:#{name}"
    end
  end
end

abort errors.join("\n") unless errors.empty?
puts "OpenAPI: #{documented.size} registered operations, local references and #{payloads.values.sum(&:size)} payloads verified."
