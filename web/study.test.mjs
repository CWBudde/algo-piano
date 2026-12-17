import assert from 'node:assert/strict';
import test from 'node:test';
import { available, partialLimit, studyBank } from './study.js';

test('Keyboard voices require the loader and use their fitted partial counts', () => {
    for (const sound of ['cp80', 'pianet', 'harpsi-french', 'harpsi-english-lute',
        'harpsi-english-normal', 'harpsi-italian-stop1', 'harpsi-unk']) {
        assert.equal(studyBank('compact', sound), true);
        assert.equal(available('compact', sound, false), false);
        assert.equal(available('compact', sound, true), true);
        assert.equal(partialLimit(sound), sound === 'cp80' ? 12 : 24);
    }
    assert.equal(studyBank('compact', 'wurlitzer'), false);
    assert.equal(available('dwg', 'wurlitzer', true), false);
    assert.equal(available('compact', 'wurlitzer', false), true);
    assert.equal(partialLimit('wurlitzer'), 24);
    assert.equal(partialLimit('steinway'), 12);
});

test('streaming hybrid is a private Steinway choice independent of cached study voices', () => {
    assert.equal(available('dwg-hybrid', 'steinway', true), true);
    assert.equal(available('dwg-hybrid', 'steinway', false), false);
    assert.equal(studyBank('dwg-hybrid', 'steinway'), false);
    for (const sound of ['harpsi-french', 'rhodes', 'wurlitzer', 'cp80', 'salamander']) {
        assert.equal(available('dwg-hybrid', sound, true), false);
    }
});
