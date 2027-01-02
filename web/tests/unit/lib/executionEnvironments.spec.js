import { expect } from 'chai';
import {
  TEMPLATE_DEFAULT, TEMPLATE_NONE, hasExecutionEnvironments, imageRegistry, inheritedEnvironment,
  isImageReference, isImageTagMissing, templateChoice, templateFields,
} from '@/lib/executionEnvironments';

describe('lib/executionEnvironments', () => {
  it('tells a server without environments from a plan without them', () => {
    expect(hasExecutionEnvironments(undefined)).to.equal(false);
    expect(hasExecutionEnvironments({})).to.equal(false);
    expect(hasExecutionEnvironments({ execution_environments: false })).to.equal(true);
    expect(hasExecutionEnvironments({ execution_environments: true })).to.equal(true);
  });

  it('accepts references to images only', () => {
    [
      'alpine', 'semaphoreui/job:latest', 'quay.io/ansible/awx-ee:24.6.1',
      'localhost:5000/a/b_c:1', `acme/job@sha256:${'a'.repeat(64)}`,
      '[2001:db8::1]:5000/team/job:1', '[::1]/job',
    ].forEach((image) => expect(isImageReference(image), image).to.equal(true));
    [
      '', null, 'Acme/Job', 'a b', 'https://quay.io/a', 'acme/job:', '-v /:/host alpine',
      'alpine;id', 'acme//job', '[2001:db8::1]', '[host]/job', '[::1/job',
    ].forEach((image) => expect(isImageReference(image), String(image)).to.equal(false));
  });

  it('reads the registry as Docker does', () => {
    expect(imageRegistry('alpine:3')).to.equal('docker.io');
    expect(imageRegistry('acme/job')).to.equal('docker.io');
    expect(imageRegistry('index.docker.io/acme/job')).to.equal('docker.io');
    expect(imageRegistry('registry-1.docker.io/acme/job')).to.equal('docker.io');
    expect(imageRegistry('Quay.io/acme/job')).to.equal('quay.io');
    expect(imageRegistry('REGISTRY/acme/job:2')).to.equal('registry');
    expect(imageRegistry('localhost/job')).to.equal('localhost');
    expect(imageRegistry('host:5000/job')).to.equal('host:5000');
    expect(imageRegistry('[2001:DB8::1]:5000/job')).to.equal('[2001:db8::1]:5000');
    expect(imageRegistry(null)).to.equal('docker.io');
  });

  it('does not take the port of a registry for a tag', () => {
    expect(isImageTagMissing('host:5000/job')).to.equal(true);
    expect(isImageTagMissing('[::1]:5000/job')).to.equal(true);
    expect(isImageTagMissing('host:5000/job:1')).to.equal(false);
    expect(isImageTagMissing(`job@sha256:${'a'.repeat(64)}`)).to.equal(false);
    expect(isImageTagMissing('')).to.equal(false);
  });

  it('turns the choice of a template into its fields and back', () => {
    [TEMPLATE_DEFAULT, TEMPLATE_NONE, 7].forEach((choice) => {
      expect(templateChoice(templateFields(choice))).to.equal(choice);
    });
    expect(templateChoice({})).to.equal(TEMPLATE_DEFAULT);
  });

  it('finds the default of the project', () => {
    const project = { id: 2, project_default: true };
    expect(inheritedEnvironment([{ id: 1 }, project])).to.equal(project);
    expect(inheritedEnvironment([{ id: 3 }])).to.equal(null);
  });
});
