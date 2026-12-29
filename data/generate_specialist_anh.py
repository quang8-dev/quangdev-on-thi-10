#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
Generator 60 đề Tiếng Anh chuyên (gốc) cho QuangDev Ôn Thi 10.

Mỗi đề 24 câu, 90 phút, thang 10:
  8 ngữ pháp nâng cao (MCQ)          x 0,25 = 2,00
  4 word form (điền đáp án)          x 0,50 = 2,00
  4 collocation / phrasal verb (MCQ) x 0,25 = 1,00
  4 đọc hiểu (MCQ, 1 đoạn văn gốc)   x 0,25 = 1,00
  3 viết lại câu                     x 0,50 = 1,50
  1 viết đoạn văn                    x 2,50 = 2,50
Tổng = 10,00 điểm.

Ngân hàng câu hỏi được xây bằng các họ mẫu (template families) kết hợp
tình huống/từ vựng gốc, nên số prompt khác nhau lớn hơn nhiều số câu
cần dùng; việc phân bổ dùng vòng lặp xáo trộn có seed cố định để hạn
chế tối đa lặp giữa các đề và không trùng prompt trong cùng một đề.

Chạy:  python3 data/generate_specialist_anh.py
Kết quả: data/specialist-parts/anh.json  (list 60 exam)
"""
import json
import random
import re
from collections import Counter
from pathlib import Path

SEED = 20261229
OUT = Path(__file__).resolve().parent / "specialist-parts" / "anh.json"

# ---------------------------------------------------------------- helpers

def mcq(prompt, correct, distractors, explanation, title):
    """Một câu trắc nghiệm nội bộ (chưa xáo trộn lựa chọn)."""
    opts = [correct] + list(distractors)
    assert len(opts) == 4, prompt
    assert len({o.strip().lower() for o in opts}) == 4, (prompt, opts)
    return {"prompt": prompt, "correct": correct, "distractors": list(distractors),
            "explanation": explanation, "title": title}


def dedupe(items):
    seen, out = set(), []
    for it in items:
        key = re.sub(r"\s+", " ", it["prompt"].strip().lower())
        if key not in seen:
            seen.add(key)
            out.append(it)
    return out


def allocate(pool, need, rng):
    """Lấy `need` mục từ pool, xáo trộn, lặp vòng khi hết pool.

    Nếu pool >= need thì không mục nào lặp lại. Nếu pool < need, mỗi mục
    xuất hiện floor(need/len) hoặc ceil lần — lặp ít nhất có thể.
    """
    pool = dedupe(pool)
    assert pool, "pool rỗng"
    result = []
    while len(result) < need:
        cycle = pool[:]
        rng.shuffle(cycle)
        result.extend(cycle)
    return result[:need], len(pool)


def fix_within_exam_duplicates(flat, per_exam):
    """Đảm bảo không trùng prompt trong cùng một đề bằng cách hoán đổi
    với một mục ở đề sau (chỉ có thể xảy ra ở ranh giới vòng lặp)."""
    n = len(flat)
    for start in range(0, n, per_exam):
        chunk = flat[start:start + per_exam]
        seen = {}
        for i, it in enumerate(chunk):
            key = it["prompt"].strip().lower()
            if key in seen:
                # tìm mục thay thế ở phía sau không trùng với đề này
                keys = {c["prompt"].strip().lower() for c in chunk}
                for j in range(start + per_exam, n):
                    if flat[j]["prompt"].strip().lower() not in keys:
                        flat[start + i], flat[j] = flat[j], flat[start + i]
                        chunk = flat[start:start + per_exam]
                        break
                else:
                    raise AssertionError("Không sửa được trùng prompt trong đề")
            seen[key] = i
    return flat


# ================================================================ NGỮ PHÁP
# Mỗi họ mẫu: tình huống gốc + quy tắc + giải thích tiếng Việt.

def grammar_pool():
    G = []
    T = "Ngữ pháp nâng cao"

    # --- 1. Đảo ngữ với Hardly / No sooner ... when/than
    hardly = [
        ("she", "reached", "reach", "the station", "the train left"),
        ("they", "finished", "finish", "dinner", "the guests arrived"),
        ("he", "entered", "enter", "the room", "the phone rang"),
        ("we", "sat down", "sit down", "at the table", "the lights went out"),
        ("I", "closed", "close", "the door", "it began to rain"),
        ("the teacher", "started", "start", "the lesson", "the bell rang"),
        ("Mai", "submitted", "submit", "her report", "the system crashed"),
        ("the children", "fallen asleep", "fall asleep", "in bed", "thunder woke them"),
        ("he", "read", "read", "the first page", "he understood the problem"),
        ("she", "parked", "park", "her car", "a traffic officer approached"),
        ("they", "launched", "launch", "the boat", "a storm approached"),
        ("I", "opened", "open", "the window", "a bird flew in"),
    ]
    for subj, pp, base, obj, clause in hardly:
        pp_full = pp if pp.split()[0] in ("sat", "fallen") else pp
        G.append(mcq(
            f"Hardly ___ {obj} when {clause}.",
            f"had {subj} {pp_full}",
            [f"{subj} had {pp_full}",
             f"had {subj} {base}" if base != pp_full else f"had {subj} {base}ing",
             f"has {subj} {pp_full}"],
            "Sau 'Hardly' ở đầu câu phải đảo ngữ: Hardly + had + chủ ngữ + phân từ quá khứ + when + mệnh đề quá khứ đơn. "
            f"Vì vậy đáp án đúng là 'had {subj} {pp_full}'; không đảo ngữ hoặc dùng 'has' đều sai vì hành động xảy ra trước một hành động quá khứ khác.",
            T))
    no_sooner = [
        ("she", "arrived", "arrive", "home", "it started to snow"),
        ("he", "sat down", "sit down", "on the bench", "a dog ran towards him"),
        ("they", "opened", "open", "the shop", "customers rushed in"),
        ("I", "finished", "finish", "the exam", "the teacher collected the papers"),
        ("we", "left", "leave", "the village", "the road was flooded"),
        ("the film", "started", "start", "in the cinema", "the power went off"),
        ("she", "hung up", "hang up", "the phone", "it rang again"),
        ("he", "won", "win", "the prize", "reporters surrounded him"),
    ]
    for subj, pp, base, obj, clause in no_sooner:
        G.append(mcq(
            f"No sooner ___ {obj} than {clause}.",
            f"had {subj} {pp}",
            [f"{subj} had {pp}", f"did {subj} {pp}", f"has {subj} {pp}"],
            "Cấu trúc cố định: No sooner + had + chủ ngữ + phân từ quá khứ + than + mệnh đề quá khứ đơn, nghĩa là 'vừa mới... thì...'. "
            f"Đáp án 'had {subj} {pp}' vừa đảo ngữ đúng vừa đúng thì; 'did ... {pp}' sai dạng động từ.",
            T))

    # --- 2. Đảo ngữ Not until / Only after / Only when
    not_until = [
        ("midnight", "she", "realise", "realised", "her mistake"),
        ("the next day", "they", "understand", "understood", "the announcement"),
        ("he was forty", "he", "learn", "learned", "to swim"),
        ("the rain stopped", "we", "leave", "left", "the shelter"),
        ("she read the letter", "she", "know", "knew", "the truth"),
        ("2015", "the bridge", "open", "opened", "to traffic"),
        ("the teacher explained it again", "I", "understand", "understood", "the rule"),
        ("winter came", "they", "appreciate", "appreciated", "their warm coats"),
        ("the meeting ended", "he", "notice", "noticed", "the missing file"),
        ("she moved abroad", "she", "value", "valued", "her mother tongue"),
    ]
    for when, subj, base, past, obj in not_until:
        G.append(mcq(
            f"Not until {when} ___ {obj}.",
            f"did {subj} {base}",
            [f"{subj} did {base}", f"does {subj} {base}", f"did {subj} {past}"],
            "Khi 'Not until...' đứng đầu câu, mệnh đề chính phải đảo ngữ với trợ động từ: Not until + mốc thời gian + did + chủ ngữ + động từ nguyên thể. "
            f"Do đó chọn 'did {subj} {base}'; sau 'did' không dùng động từ quá khứ.",
            T))
    only_after = [
        ("checking the figures twice", "she", "sign", "signed", "the contract"),
        ("the storm had passed", "the boats", "return", "returned", "to the harbour"),
        ("reading the instructions", "he", "start", "started", "the machine"),
        ("she had saved enough money", "she", "buy", "bought", "a small flat"),
        ("the doctor arrived", "the patient", "calm down", "calmed down", "completely"),
        ("they had practised for months", "they", "perform", "performed", "on stage"),
        ("the road was repaired", "buses", "run", "ran", "again"),
        ("he apologised sincerely", "she", "forgive", "forgave", "him"),
    ]
    for cond, subj, base, past, obj in only_after:
        G.append(mcq(
            f"Only after {cond} ___ {obj}.",
            f"did {subj} {base}",
            [f"{subj} {past}", f"does {subj} {base}", f"did {subj} {past}"],
            "'Only after...' ở đầu câu kéo theo đảo ngữ ở mệnh đề chính: Only after + ... + did + chủ ngữ + động từ nguyên thể (quá khứ). "
            f"Đáp án đúng là 'did {subj} {base}'; giữ nguyên trật tự thường hoặc chia quá khứ sau 'did' đều sai.",
            T))

    # --- 3. Never / Seldom / Little / Rarely đảo ngữ
    neg_adv = [
        ("Never", "have I seen", "I have seen", "did I saw", "I saw", "such a beautiful sunset before"),
        ("Never", "has she visited", "she has visited", "did she visited", "she visit", "such a remote island before"),
        ("Seldom", "does he complain", "he does complain", "does he complains", "he complain", "about his work"),
        ("Rarely", "do we meet", "we do meet", "does we meet", "we meets", "such a generous person"),
        ("Little", "did he know", "he did know", "does he knew", "he knows", "that the letter would change his life"),
        ("Never", "had they experienced", "they had experienced", "did they experienced", "they experience", "such cold weather before that winter"),
        ("Seldom", "have I heard", "I have heard", "did I heard", "I hear", "such a moving story"),
        ("Rarely", "does she make", "she does make", "does she makes", "she make", "a mistake in her calculations"),
        ("Little", "did she realise", "she did realise", "does she realised", "she realise", "how much the trip would teach her"),
        ("Never", "will I forget", "I will forget", "do I forgets", "I forgets", "the kindness you showed me"),
    ]
    for adv, correct, d1, d2, d3, rest in neg_adv:
        G.append(mcq(
            f"{adv} ___ {rest}.", correct, [d1, d2, d3],
            f"Trạng từ phủ định/hạn chế '{adv}' đứng đầu câu thì phải đảo trợ động từ lên trước chủ ngữ (giống câu hỏi). "
            f"Vì vậy chọn '{correct}'; các lựa chọn còn lại hoặc không đảo ngữ hoặc chia sai dạng động từ.",
            T))

    # --- 4. Thức giả định (subjunctive): It is essential that... / demand that...
    subj_adj = ["essential", "vital", "important", "necessary", "crucial", "desirable"]
    subj_people = ["he", "she", "every student", "the manager", "each candidate", "the team leader"]
    subj_comp = ["present at the meeting", "on time for the interview",
                 "informed of the change", "given a fair chance",
                 "careful with the data", "ready before noon"]
    for i, adj in enumerate(subj_adj):
        for j in range(4):
            person = subj_people[(i + j) % len(subj_people)]
            comp = subj_comp[(i * 2 + j) % len(subj_comp)]
            G.append(mcq(
                f"It is {adj} that {person} ___ {comp}.",
                "be", ["is", "was", "being"],
                f"Sau 'It is {adj} that...' tiếng Anh dùng thức giả định: động từ ở dạng nguyên thể không chia, với động từ 'be' luôn là 'be' cho mọi chủ ngữ. "
                "Chọn 'be'; 'is/was' là dạng thường, không dùng trong cấu trúc yêu cầu/đề nghị trang trọng này.",
                T))
    demand = [
        ("The manager demanded", "every report", "be submitted", "is submitted", "was submitted", "submitting", "before Friday"),
        ("The teacher insisted", "each student", "hand in", "hands in", "handed in", "handing in", "the essay on time"),
        ("The doctor recommended", "he", "take", "takes", "took", "taking", "a complete rest"),
        ("The committee proposed", "the meeting", "be postponed", "is postponed", "was postponed", "postponing", "until Monday"),
        ("She suggested", "we", "leave", "leaves", "left", "leaving", "earlier to avoid traffic"),
        ("The rules require", "every visitor", "wear", "wears", "wore", "wearing", "an identity badge"),
        ("He urged", "the council", "act", "acts", "acted", "acting", "immediately"),
        ("It was suggested", "the price", "be reduced", "is reduced", "was reduced", "reducing", "for students"),
        ("The director ordered", "the gate", "be closed", "is closed", "was closed", "closing", "at sunset"),
        ("I recommend", "she", "apply", "applies", "applied", "applying", "for the scholarship"),
        ("The law requires", "drivers", "wear", "wears", "wore", "wearing", "seat belts"),
        ("She demanded", "he", "apologise", "apologises", "apologised", "apologising", "at once"),
    ]
    for lead, subj, correct, d1, d2, d3, rest in demand:
        G.append(mcq(
            f"{lead} that {subj} ___ {rest}.", correct, [d1, d2, d3],
            "Sau động từ yêu cầu/đề nghị (demand, insist, recommend, propose, require...) + that, động từ trong mệnh đề that ở dạng nguyên thể không chia (thức giả định). "
            f"Vì thế chọn '{correct}'; chia theo chủ ngữ hoặc dùng quá khứ đều không đúng cấu trúc này.",
            T))

    # --- 5. Câu điều kiện hỗn hợp và loại 2/3
    mixed = [
        ("If she had taken a map", "she", "would not be", "will not be", "is not", "had not been", "lost now"),
        ("If he were more careful", "he", "would not have made", "will not make", "does not make", "had not made", "that mistake yesterday"),
        ("If I had saved money last year", "I", "would be", "will be", "am", "had been", "able to travel now"),
        ("If she spoke French", "she", "would have got", "will get", "gets", "had got", "the job last month"),
        ("If they had left earlier", "they", "would not be", "will not be", "are not", "had not been", "stuck in traffic now"),
        ("If he were taller", "he", "would have been chosen", "will be chosen", "is chosen", "had been chosen", "for the team yesterday"),
        ("If we had booked tickets in advance", "we", "would not have to", "will not have to", "do not have to", "had not had to", "queue now"),
        ("If I knew her address", "I", "would have sent", "will send", "send", "had sent", "her a card last week"),
        ("If the weather had been fine", "we", "would be", "will be", "are", "had been", "on the beach now"),
        ("If she were not so shy", "she", "would have spoken", "will speak", "speaks", "had spoken", "at the meeting yesterday"),
    ]
    for cond, subj, correct, d1, d2, d3, rest in mixed:
        G.append(mcq(
            f"{cond}, {subj} ___ {rest}.", correct, [d1, d2, d3],
            "Đây là câu điều kiện hỗn hợp: điều kiện ở một thời gian, kết quả ở thời gian khác (chú ý từ chỉ thời gian trong câu như 'now/yesterday'). "
            f"Kết quả không có thật tương ứng là '{correct}'; dùng 'will' hoặc hiện tại đơn sẽ biến câu thành điều kiện có thật, sai nghĩa.",
            T))
    cond23 = [
        ("If I ___ you, I would accept the offer.", "were", ["am", "was being", "be"],
         "Điều kiện loại 2 (không có thật ở hiện tại): If + chủ ngữ + were (dùng cho mọi ngôi trong văn phong chuẩn) + would + động từ nguyên thể. Chọn 'were'."),
        ("If it ___ tomorrow, we will stay at home.", "rains", ["will rain", "rained", "would rain"],
         "Điều kiện loại 1 (có thể xảy ra): mệnh đề If dùng hiện tại đơn, mệnh đề chính dùng will. Chọn 'rains', không dùng 'will' sau If."),
        ("If she ___ harder last term, she would have passed.", "had studied", ["studied", "studies", "would study"],
         "Điều kiện loại 3 (không có thật trong quá khứ): If + had + phân từ quá khứ, mệnh đề chính would have + phân từ. Chọn 'had studied'."),
        ("Were she here now, she ___ us.", "would help", ["will help", "helps", "had helped"],
         "Đảo ngữ điều kiện loại 2 bỏ 'if': Were + chủ ngữ + ... , mệnh đề chính dùng would + động từ nguyên thể. Chọn 'would help'."),
        ("Had I known about the traffic, I ___ earlier.", "would have left", ["will leave", "leave", "would leave"],
         "Đảo ngữ điều kiện loại 3: Had + chủ ngữ + phân từ quá khứ thay cho If + had..., kết quả là would have + phân từ. Chọn 'would have left'."),
        ("Should you need any help, ___ me at once.", "call", ["you would call", "called", "calling"],
         "Đảo ngữ điều kiện loại 1 với 'Should' (= If you should...): mệnh đề chính dùng mệnh lệnh hoặc will. Ở đây chọn động từ mệnh lệnh 'call'."),
        ("If only I ___ the truth earlier!", "had known", ["know", "knows", "will know"],
         "'If only' + quá khứ hoàn thành diễn tả tiếc nuối về quá khứ. Chọn 'had known'."),
        ("I wish I ___ swim as well as my brother.", "could", ["can", "will", "am able"],
         "Sau 'wish' nói về khả năng không có thật ở hiện tại dùng 'could'. Chọn 'could'; 'can' chỉ dùng cho sự thật hiện tại."),
        ("She wishes she ___ the exam yesterday.", "had not failed", ["does not fail", "will not fail", "fails"],
         "'Wish' tiếc nuối việc đã xảy ra dùng quá khứ hoàn thành. Chọn 'had not failed'."),
        ("If he ___ the bus, he would not have been late.", "had caught", ["catches", "would catch", "catch"],
         "Điều kiện loại 3: If + had + phân từ quá khứ. Chọn 'had caught'; không dùng 'would' trong mệnh đề If."),
    ]
    for prompt, correct, dists, expl in cond23:
        G.append(mcq(prompt, correct, dists, expl, T))

    # --- 6. Động từ khuyết thiếu hoàn thành (suy đoán / trách móc)
    modal_perf = [
        ("He ___ the bus; his car is still here and he arrived very late.", "must have missed",
         ["must miss", "should miss", "can have missed"],
         "Suy đoán gần như chắc chắn về quá khứ dùng 'must have + phân từ quá khứ'. Bằng chứng (xe còn ở nhà, đến muộn) cho thấy chắc hẳn anh ấy đã lỡ xe buýt."),
        ("She ___ the letter; nobody has received it yet.", "can't have sent",
         ["must have sent", "should send", "can send"],
         "Suy đoán phủ định gần như chắc chắn về quá khứ dùng 'can't have + phân từ'. Chưa ai nhận thư nên chắc hẳn cô ấy chưa gửi."),
        ("You ___ me earlier; I could have helped you.", "should have told",
         ["must tell", "can have told", "will have told"],
         "'Should have + phân từ' dùng để trách/tiếc việc lẽ ra nên làm trong quá khứ nhưng đã không làm. Chọn 'should have told'."),
        ("They ___ lost; they know this city very well.", "can't have got",
         ["must have got", "should get", "may get"],
         "Họ thông thạo thành phố nên không thể đã bị lạc: suy đoán phủ định quá khứ là 'can't have got'."),
        ("The ground is wet. It ___ during the night.", "must have rained",
         ["must rain", "should rain", "can rain"],
         "Mặt đất ướt là bằng chứng hiện tại của việc quá khứ: 'must have rained' = chắc hẳn đã mưa."),
        ("He ___ the meeting; I saw him in the office at that time.", "can't have attended",
         ["must have attended", "should attend", "will attend"],
         "Người nói thấy anh ấy ở văn phòng cùng lúc nên anh ấy không thể đã dự họp: dùng 'can't have attended'."),
        ("You ___ so much money on that bag; it was not necessary.", "needn't have spent",
         ["mustn't have spent", "can't have spent", "shouldn't spend"],
         "'Needn't have + phân từ' = đã làm một việc không cần thiết. Chọn 'needn't have spent'; khác với 'didn't need to' (có thể đã không làm)."),
        ("She ___ the answer; she looked completely puzzled.", "can't have known",
         ["must have known", "should know", "will have known"],
         "Vẻ bối rối cho thấy chắc hẳn cô ấy không biết đáp án: 'can't have known'."),
        ("We ___ earlier; now all the tickets are sold out.", "should have booked",
         ["must book", "can have booked", "will book"],
         "Tiếc nuối/trách móc việc lẽ ra nên đặt vé sớm: 'should have booked'."),
        ("Someone ___ my umbrella; it is not where I left it.", "must have taken",
         ["must take", "should take", "can take"],
         "Ô biến mất khỏi chỗ để là bằng chứng: chắc hẳn ai đó đã lấy, dùng 'must have taken'."),
        ("He ___ ill yesterday; he played football all afternoon.", "can't have been",
         ["must have been", "should be", "will have been"],
         "Chơi bóng cả buổi chiều thì không thể đã ốm: suy đoán phủ định 'can't have been'."),
        ("I ___ my keys at home; they are not in my bag.", "must have left",
         ["must leave", "should leave", "can leave"],
         "Không thấy chìa khóa trong túi nên chắc hẳn đã để quên ở nhà: 'must have left'."),
    ]
    for prompt, correct, dists, expl in modal_perf:
        G.append(mcq(prompt, correct, dists, expl, T))

    # --- 7. Thể sai khiến have/get something done
    causative = [
        ("her bike", "repaired", "repair"), ("his hair", "cut", "cut"),
        ("the house", "painted", "paint"), ("her watch", "fixed", "fix"),
        ("the documents", "translated", "translate"), ("his car", "washed", "wash"),
        ("the roof", "repaired", "repair"), ("her dress", "made", "make"),
        ("the report", "checked", "check"), ("his teeth", "examined", "examine"),
        ("the garden", "cleaned", "clean"), ("her phone screen", "replaced", "replace"),
    ]
    caus_people = [("She", "her"), ("He", "his"), ("Mrs Lan", "her"), ("Mr Nam", "his")]
    for i, (obj, pp, base) in enumerate(causative):
        for j in range(2):
            person, _ = caus_people[(i + j) % len(caus_people)]
            # giữ tính từ sở hữu trong obj như đã viết; chỉ đổi chủ ngữ khi khớp giới tính đơn giản
            subj = "She" if obj.startswith("her") else ("He" if obj.startswith("his") else person)
            if j == 1:
                subj = {"She": "My sister", "He": "My brother"}.get(subj, "The manager")
            G.append(mcq(
                f"{subj} had {obj} ___ yesterday.",
                pp, [base if base != pp else base + "s",
                     base + "ing" if not base.endswith("e") else base[:-1] + "ing",
                     "to " + base],
                "Cấu trúc sai khiến bị động: have + tân ngữ + phân từ quá khứ (have something done) nghĩa là nhờ/thuê người khác làm. "
                f"Vì vậy chọn phân từ '{pp}'; động từ nguyên thể hoặc V-ing sau tân ngữ đều sai cấu trúc này.",
                T))

    # --- 8. Bị động tường thuật: be said/believed/thought to...
    reporting = [
        ("The new bridge", "is said", "to be completed", "complete", "completing", "to complete", "next year"),
        ("The old manuscript", "is believed", "to have been written", "write", "writing", "to write", "in the 18th century"),
        ("The company", "is expected", "to announce", "announces", "announcing", "announced", "higher profits this year"),
        ("He", "is thought", "to be living", "lives", "living", "to live in", "abroad at present"),
        ("The painting", "is known", "to have been stolen", "steal", "stealing", "to steal", "during the war"),
        ("She", "is considered", "to be", "is", "being", "be", "one of the best singers of her generation"),
        ("The medicine", "is reported", "to reduce", "reduces", "reducing", "reduced", "pain effectively"),
        ("They", "are believed", "to have left", "leave", "leaving", "to leaving", "the country last week"),
        ("The festival", "is expected", "to attract", "attracts", "attracting", "attracted", "thousands of visitors"),
        ("He", "is said", "to have won", "win", "winning", "to winning", "many prizes as a child"),
    ]
    for subj, verb, correct, d1, d2, d3, rest in reporting:
        G.append(mcq(
            f"{subj} {verb} ___ {rest}.", correct, [d1, d2, d3],
            f"Bị động tường thuật: chủ ngữ + {verb} + to-infinitive (to have + phân từ nếu việc xảy ra trước). "
            f"Chọn '{correct}' để đúng cấu trúc và đúng quan hệ thời gian; động từ chia thì thường không đứng sau '{verb}'.",
            T))

    return G


def grammar_pool_b():
    G = []
    T = "Ngữ pháp nâng cao"

    # --- 9. Mệnh đề phân từ (participle clauses)
    participle = [
        ("___ the report, she sent it to her manager.", "Having finished",
         ["Finish", "To finishing", "She finishing"],
         "Hai hành động cùng chủ ngữ, hành động trước dùng 'Having + phân từ quá khứ'. Chọn 'Having finished' (hoàn thành xong rồi mới gửi)."),
        ("___ in 1990, the bridge is still in excellent condition.", "Built",
         ["Building", "To build", "Build"],
         "Cầu được xây (bị động) nên mệnh đề rút gọn dùng phân từ quá khứ 'Built'. 'Building' mang nghĩa cây cầu tự xây, sai nghĩa."),
        ("___ by the loud noise, the baby woke up crying.", "Disturbed",
         ["Disturbing", "Disturb", "To disturb"],
         "Em bé bị làm phiền (bị động) nên dùng phân từ quá khứ 'Disturbed'. 'Disturbing' mang nghĩa chủ động 'gây phiền'."),
        ("___ along the river, we saw many old houses.", "Walking",
         ["Walked", "To walked", "Walk"],
         "Chủ ngữ 'we' thực hiện hành động đi bộ cùng lúc với hành động chính nên dùng V-ing 'Walking' để rút gọn mệnh đề."),
        ("___ the news, he rushed home immediately.", "Having heard",
         ["Hear", "Heard", "To hearing"],
         "Nghe tin xảy ra trước việc vội về nhà, cùng chủ ngữ, nên dùng 'Having heard'."),
        ("___ with care, this machine can last for decades.", "Used",
         ["Using", "Use", "To using"],
         "Máy được sử dụng (bị động) nên dùng phân từ quá khứ 'Used' trong mệnh đề rút gọn điều kiện."),
        ("___ in a small village, she knows everyone there.", "Living",
         ["Lived", "To lived", "Live"],
         "Cô ấy sống ở làng (chủ động, cùng lúc) nên rút gọn bằng V-ing 'Living'."),
        ("___ the door, he realised he had left his keys inside.", "Having locked",
         ["Lock", "To locking", "He locking"],
         "Khóa cửa xong mới nhận ra, hai hành động nối tiếp cùng chủ ngữ: dùng 'Having locked'."),
        ("___ by heavy rain, the match was postponed.", "Affected",
         ["Affecting", "Affect", "To affect"],
         "Trận đấu bị ảnh hưởng bởi mưa (bị động) nên dùng phân từ quá khứ 'Affected'."),
        ("___ her homework, Mai went out to play.", "Having done",
         ["Do", "To doing", "She doing"],
         "Làm bài tập xong rồi mới đi chơi: hành động trước dùng 'Having done'."),
        ("___ from the top of the hill, the town looks tiny.", "Seen",
         ["Seeing", "See", "To seeing"],
         "Thị trấn được nhìn từ trên đồi (bị động) nên dùng 'Seen', không dùng 'Seeing' (thị trấn không tự nhìn)."),
        ("___ tired after the long journey, they went straight to bed.", "Feeling",
         ["Felt", "To felt", "Feel"],
         "Cảm thấy mệt là trạng thái chủ động của chủ ngữ 'they', rút gọn bằng V-ing 'Feeling'."),
    ]
    for prompt, correct, dists, expl in participle:
        G.append(mcq(prompt, correct, dists, expl, T))

    # --- 10. Mệnh đề quan hệ nâng cao
    relative = [
        ("The man ___ I spoke yesterday is our new neighbour.", "to whom",
         ["whom to", "which", "whose"],
         "Giới từ 'to' đứng trước đại từ quan hệ chỉ người trong văn phong trang trọng: 'to whom'. 'Which' dùng cho vật, 'whose' chỉ sở hữu."),
        ("The house ___ roof was damaged in the storm is being repaired.", "whose",
         ["which", "whom", "where"],
         "'Whose' chỉ sở hữu (mái của ngôi nhà) và đứng trước danh từ 'roof'. Chọn 'whose'."),
        ("He arrived two hours late, ___ annoyed everyone.", "which",
         ["that", "what", "who"],
         "Trong mệnh đề quan hệ không xác định, 'which' có thể thay cho cả mệnh đề trước (việc đến muộn). Không dùng 'that' sau dấu phẩy."),
        ("This is the reason ___ he left the company.", "why",
         ["which", "what", "whose"],
         "Sau 'the reason' dùng 'why' để chỉ lý do. Chọn 'why'."),
        ("The village ___ she was born has changed a lot.", "where",
         ["which", "when", "whose"],
         "'Where' thay cho trạng từ chỉ nơi chốn (in the village). Chọn 'where'."),
        ("She is the only student ___ has finished the test.", "who",
         ["whom", "whose", "which"],
         "Đại từ quan hệ làm chủ ngữ chỉ người là 'who'. 'Whom' làm tân ngữ, 'which' chỉ vật."),
        ("The book ___ cover is red belongs to me.", "whose",
         ["which", "that", "whom"],
         "Bìa của cuốn sách: sở hữu dùng 'whose' + danh từ. Chọn 'whose'."),
        ("I will never forget the day ___ we first met.", "when",
         ["where", "whose", "whom"],
         "'When' thay cho trạng từ chỉ thời gian sau danh từ 'the day'. Chọn 'when'."),
        ("The woman ___ bag was stolen reported it to the police.", "whose",
         ["who", "whom", "which"],
         "Túi của người phụ nữ: dùng 'whose' chỉ sở hữu trước danh từ 'bag'."),
        ("He lent me some money, ___ was very kind of him.", "which",
         ["that", "what", "it"],
         "'Which' sau dấu phẩy thay cho cả việc cho vay tiền ở mệnh đề trước. Không dùng 'that' trong mệnh đề không xác định."),
        ("The scientist ___ research won the prize is only thirty.", "whose",
         ["who", "whom", "which"],
         "Nghiên cứu của nhà khoa học: 'whose' + danh từ chỉ sở hữu. Chọn 'whose'."),
        ("That is the hotel ___ we stayed last summer.", "where",
         ["which", "when", "what"],
         "Khách sạn là nơi chốn, động từ 'stayed' không có tân ngữ nên dùng 'where' (= in which)."),
        ("Students ___ hand in their work late will lose marks.", "who",
         ["whom", "whose", "which"],
         "Đại từ quan hệ làm chủ ngữ cho 'hand in', chỉ người, nên dùng 'who'."),
        ("The letter ___ she wrote yesterday has not arrived yet.", "that",
         ["whose", "where", "when"],
         "Tân ngữ chỉ vật của 'wrote' dùng 'that' (hoặc which). Các lựa chọn còn lại chỉ sở hữu/nơi chốn/thời gian, sai chức năng."),
    ]
    for prompt, correct, dists, expl in relative:
        G.append(mcq(prompt, correct, dists, expl, T))

    # --- 11. Câu chẻ (cleft sentences)
    cleft = [
        ("It was the manager ___ approved the plan, not the director.", "who",
         ["which", "whose", "whom"],
         "Câu chẻ nhấn mạnh chủ ngữ chỉ người: It was + người + who + động từ. Chọn 'who'."),
        ("What I need most ___ a quiet room to study in.", "is",
         ["are", "be", "being"],
         "Mệnh đề 'What I need most' được coi là chủ ngữ số ít nên động từ là 'is'."),
        ("It was in the library ___ she found the rare book.", "that",
         ["which", "whose", "whom"],
         "Câu chẻ nhấn mạnh nơi chốn dùng 'that': It was + nơi chốn + that + mệnh đề. Chọn 'that'."),
        ("All she wants ___ to be left alone.", "is",
         ["are", "be", "were"],
         "'All she wants' là chủ ngữ số ít, động từ hiện tại là 'is'."),
        ("It was his honesty ___ impressed the interviewers.", "that",
         ["who", "whom", "whose"],
         "Nhấn mạnh một phẩm chất/vật trừu tượng trong câu chẻ dùng 'that'. Chọn 'that'."),
        ("What surprised us ___ his sudden decision to resign.", "was",
         ["were", "be", "being"],
         "Chủ ngữ 'What surprised us' số ít, quá khứ là 'was'."),
        ("It is teamwork ___ makes this project succeed.", "that",
         ["who", "whom", "whose"],
         "Câu chẻ nhấn mạnh 'teamwork' (khái niệm) dùng 'that', không dùng 'who' cho vật/khái niệm."),
        ("The person ___ I admire most is my grandmother.", "whom",
         ["whose", "where", "when"],
         "Đại từ quan hệ làm tân ngữ của 'admire', chỉ người, văn phong trang trọng dùng 'whom'."),
    ]
    for prompt, correct, dists, expl in cleft:
        G.append(mcq(prompt, correct, dists, expl, T))

    # --- 12. So sánh kép và cấu trúc so sánh nâng cao
    double_comp = [
        ("practise English", "the more fluently", "fluently"),
        ("read", "the wider", "wide"),
        ("exercise", "the stronger", "strong"),
        ("study grammar", "the more accurately", "accurately"),
        ("save money", "the more secure", "secure"),
        ("listen to music", "the more relaxed", "relaxed"),
        ("write essays", "the more clearly", "clearly"),
        ("travel", "the more open-minded", "open-minded"),
        ("sleep well", "the more energetic", "energetic"),
        ("ask questions", "the deeper", "deep"),
    ]
    comp_tail = {
        "the more fluently": "you will speak", "the wider": "your vocabulary becomes",
        "the stronger": "your body gets", "the more accurately": "you will write",
        "the more secure": "your future feels", "the more relaxed": "you feel",
        "the more clearly": "you express your ideas", "the more open-minded": "you become",
        "the more energetic": "you feel in the morning", "the deeper": "your understanding grows",
    }
    for act, correct, base in double_comp:
        G.append(mcq(
            f"The more you {act}, ___ {comp_tail[correct]}.",
            correct,
            [correct.replace("the ", "", 1), "the most " + base, base + " more"],
            "So sánh kép: The + so sánh hơn + mệnh đề, the + so sánh hơn + mệnh đề (càng... càng...). "
            f"Vế thứ hai phải bắt đầu bằng 'the' + dạng so sánh hơn: '{correct}'. Dạng so sánh nhất không dùng trong cấu trúc này.",
            T))
    comp2 = [
        ("This exercise is ___ more difficult than the last one.", "far", ["very", "more", "most"],
         "Trước so sánh hơn dùng 'far/much/a lot' để nhấn mạnh mức độ chênh lệch, không dùng 'very'. Chọn 'far'."),
        ("She runs twice as ___ as her brother.", "fast", ["faster", "fastest", "fastly"],
         "Cấu trúc 'twice as + tính từ/trạng từ nguyên thể + as' chỉ gấp đôi. Chọn 'fast'."),
        ("The new model is much ___ than the old one.", "better", ["good", "best", "well"],
         "Sau 'much' nhấn mạnh so sánh hơn của 'good' là 'better'. Chọn 'better'."),
        ("He is not as tall ___ his father.", "as", ["than", "to", "like"],
         "So sánh bằng phủ định: not as + tính từ + as. Chọn 'as'."),
        ("Of the two sisters, Mai is ___.", "the taller", ["tallest", "more tall", "tall"],
         "So sánh giữa hai người dùng so sánh hơn có 'the': 'the taller'. So sánh nhất dùng cho từ ba đối tượng trở lên."),
        ("This is by far ___ film I have ever seen.", "the best", ["better", "good", "the better"],
         "'By far' đi với so sánh nhất: by far the best. Chọn 'the best'."),
        ("The sooner we start, ___ we will finish.", "the earlier", ["earlier", "the earliest", "early"],
         "So sánh kép 'The sooner..., the earlier...' (càng sớm... càng sớm). Vế hai cần 'the' + so sánh hơn."),
        ("She speaks English more fluently ___ I do.", "than", ["as", "to", "from"],
         "So sánh hơn đi với 'than'. Chọn 'than'."),
    ]
    for prompt, correct, dists, expl in comp2:
        G.append(mcq(prompt, correct, dists, expl, T))

    # --- 13. Hòa hợp chủ ngữ - động từ / lượng từ
    agreement = [
        ("Neither of the answers ___ correct.", "is", ["are", "be", "were being"],
         "'Neither of + danh từ số nhiều' trong văn phong chuẩn đi với động từ số ít. Chọn 'is'."),
        ("Each of the students ___ a locker.", "has", ["have", "are having", "were"],
         "'Each' luôn đi với động từ số ít dù theo sau là 'of the students'. Chọn 'has'."),
        ("The number of visitors ___ increased this year.", "has", ["have", "are", "were"],
         "'The number of...' là chủ ngữ số ít (con số), động từ 'has'. Khác với 'a number of' = nhiều."),
        ("A number of students ___ absent today.", "are", ["is", "was", "has been"],
         "'A number of + danh từ số nhiều' nghĩa là 'nhiều', động từ số nhiều 'are'."),
        ("None of the water ___ wasted.", "was", ["were", "are", "have been"],
         "'None of' + danh từ không đếm được (water) đi với động từ số ít. Chọn 'was'."),
        ("Everybody in the class ___ ready for the test.", "is", ["are", "were", "have"],
         "Đại từ bất định 'everybody' luôn số ít. Chọn 'is'."),
        ("The news ___ surprising to everyone.", "was", ["were", "are", "have been"],
         "'News' tận cùng bằng -s nhưng là danh từ không đếm được số ít. Chọn 'was'."),
        ("Physics ___ my favourite subject at school.", "is", ["are", "were", "have been"],
         "Tên môn học tận cùng -ics (physics, mathematics) đi với động từ số ít. Chọn 'is'."),
        ("Both of my parents ___ teachers.", "are", ["is", "was", "has been"],
         "'Both' chỉ hai người, động từ số nhiều 'are'."),
        ("Either you or he ___ responsible for the keys.", "is", ["are", "were", "have been"],
         "Với 'either...or', động từ hòa hợp với chủ ngữ gần nhất ('he') nên dùng 'is'."),
        ("There ___ a lot of furniture in the room.", "is", ["are", "were", "have"],
         "'Furniture' không đếm được nên 'There is'. Chọn 'is'."),
        ("Ten kilometres ___ a long way to walk.", "is", ["are", "were", "have been"],
         "Khoảng cách/thời gian/tiền bạc coi như một đơn vị nên động từ số ít 'is'."),
    ]
    for prompt, correct, dists, expl in agreement:
        G.append(mcq(prompt, correct, dists, expl, T))

    # --- 14. Mạo từ và danh từ không đếm được / few-little
    articles = [
        ("She plays ___ piano beautifully.", "the", ["a", "an", "— (no article)"],
         "Trước tên nhạc cụ dùng 'the': play the piano. Chọn 'the'."),
        ("___ honesty is the best policy.", "— (no article)", ["The", "A", "An"],
         "Danh từ trừu tượng nói chung (honesty) không dùng mạo từ. Chọn không mạo từ."),
        ("He is ___ honest man.", "an", ["a", "the", "— (no article)"],
         "'Honest' bắt đầu bằng âm nguyên âm (h câm) nên dùng 'an'. Chọn 'an'."),
        ("She goes to work by ___ bus every day.", "— (no article)", ["the", "a", "an"],
         "Phương tiện giao thông trong cụm 'by bus/train/car' không dùng mạo từ. Chọn không mạo từ."),
        ("___ sun rises in the east.", "The", ["A", "An", "— (no article)"],
         "Vật duy nhất (mặt trời) dùng 'the'. Chọn 'The'."),
        ("He gave me ___ useful advice yesterday.", "some", ["a", "an", "many"],
         "'Advice' không đếm được, không dùng a/an/many; dùng 'some'. Muốn đếm phải nói 'a piece of advice'."),
        ("There is too ___ traffic in the city centre.", "much", ["many", "few", "a few"],
         "'Traffic' không đếm được nên dùng 'much'. Chọn 'much'."),
        ("She has very ___ friends in this town, so she often feels lonely.", "few", ["a few", "little", "a little"],
         "'Few' (rất ít, gần như không có) hợp với nghĩa tiêu cực 'cô đơn'; 'a few' nghĩa là 'một vài, đủ dùng'. Chọn 'few'."),
        ("We still have ___ time before the train leaves; let us have coffee.", "a little", ["little", "few", "a few"],
         "'A little' = còn một ít (đủ để uống cà phê), nghĩa tích cực; 'little' = gần như không còn. Chọn 'a little'."),
        ("He made ___ progress in English this term.", "great", ["a great", "many", "few"],
         "'Progress' không đếm được, không dùng 'a' hay 'many'. Cụm đúng là 'make great progress'."),
        ("I need ___ information about the course.", "some", ["an", "many", "a few"],
         "'Information' không đếm được nên dùng 'some', không dùng an/many/a few."),
        ("She bought ___ furniture for her new flat.", "some", ["a", "many", "few"],
         "'Furniture' không đếm được; dùng 'some furniture' hoặc 'a piece of furniture'. Chọn 'some'."),
        ("___ Mount Everest is the highest mountain in the world.", "— (no article)", ["The", "A", "An"],
         "Tên đỉnh núi riêng không dùng mạo từ (khác với dãy núi: the Himalayas). Chọn không mạo từ."),
        ("He was ___ first student to finish the test.", "the", ["a", "an", "— (no article)"],
         "Trước số thứ tự (first, second...) dùng 'the'. Chọn 'the'."),
    ]
    for prompt, correct, dists, expl in articles:
        G.append(mcq(prompt, correct, dists, expl, T))

    # --- 15. Gerund / infinitive theo động từ
    verb_patterns = [
        ("She avoided ___ him about the problem.", "telling", ["to tell", "tell", "told"],
         "'Avoid' + V-ing. Chọn 'telling'."),
        ("They decided ___ a new house near the river.", "to buy", ["buying", "buy", "bought"],
         "'Decide' + to-infinitive. Chọn 'to buy'."),
        ("He suggested ___ by train instead of by bus.", "travelling", ["to travel", "travel", "travelled"],
         "'Suggest' + V-ing (không dùng suggest to do). Chọn 'travelling'."),
        ("She refused ___ the question.", "to answer", ["answering", "answer", "answered"],
         "'Refuse' + to-infinitive. Chọn 'to answer'."),
        ("I do not mind ___ you with your homework.", "helping", ["to help", "help", "helped"],
         "'Mind' + V-ing trong câu phủ định/câu hỏi. Chọn 'helping'."),
        ("He promised ___ me as soon as he arrived.", "to call", ["calling", "call", "called"],
         "'Promise' + to-infinitive. Chọn 'to call'."),
        ("She finished ___ the report at midnight.", "writing", ["to write", "write", "wrote"],
         "'Finish' + V-ing. Chọn 'writing'."),
        ("We cannot afford ___ a car at the moment.", "to buy", ["buying", "buy", "bought"],
         "'Afford' + to-infinitive. Chọn 'to buy'."),
        ("He kept ___ during the lesson.", "talking", ["to talk", "talk", "talked"],
         "'Keep' + V-ing = cứ tiếp tục làm gì. Chọn 'talking'."),
        ("She managed ___ the exam despite being ill.", "to pass", ["passing", "pass", "passed"],
         "'Manage' + to-infinitive = xoay xở làm được. Chọn 'to pass'."),
        ("Remember ___ the door before you leave.", "to lock", ["locking", "lock", "locked"],
         "'Remember to do' = nhớ phải làm (việc chưa làm). Chọn 'to lock'. Khác 'remember doing' = nhớ đã làm."),
        ("I remember ___ her at the conference last year.", "meeting", ["to meet", "meet", "met"],
         "'Remember doing' = nhớ lại việc đã xảy ra. Chọn 'meeting'."),
        ("He stopped ___ a rest after two hours of driving.", "to have", ["having", "have", "had"],
         "'Stop to do' = dừng lại để làm việc khác (nghỉ). Chọn 'to have'. Khác 'stop doing' = bỏ hẳn việc đang làm."),
        ("She stopped ___ sugar in her tea for health reasons.", "putting", ["to put", "put", "puts"],
         "'Stop doing' = ngừng/bỏ một thói quen. Chọn 'putting'."),
        ("Try ___ the window if the room is too hot.", "opening", ["to open", "open", "opened"],
         "'Try doing' = thử làm xem có hiệu quả không. Chọn 'opening'. Khác 'try to do' = cố gắng làm việc khó."),
        ("He tried ___ the heavy box but it was too heavy.", "to lift", ["lifting", "lift", "lifted"],
         "'Try to do' = cố gắng làm một việc khó. Chọn 'to lift'."),
        ("I regret ___ you that your application was unsuccessful.", "to tell", ["telling", "tell", "told"],
         "'Regret to tell/inform' là cách nói trang trọng khi báo tin xấu. Chọn 'to tell'."),
        ("She regrets ___ so much time on games.", "wasting", ["to waste", "waste", "wasted"],
         "'Regret doing' = hối tiếc việc đã làm. Chọn 'wasting'."),
        ("The teacher made the students ___ the exercise again.", "do", ["to do", "doing", "did"],
         "'Make + tân ngữ + động từ nguyên thể không to' (bắt ai làm gì). Chọn 'do'."),
        ("Her parents let her ___ out with friends on Saturday.", "go", ["to go", "going", "went"],
         "'Let + tân ngữ + động từ nguyên thể không to' (cho phép). Chọn 'go'."),
        ("The school allows students ___ phones during breaks.", "to use", ["use", "using", "used"],
         "'Allow + tân ngữ + to-infinitive'. Chọn 'to use' (khác make/let dùng nguyên thể không to)."),
        ("It is worth ___ this museum if you visit the city.", "visiting", ["to visit", "visit", "visited"],
         "'Be worth + V-ing' = đáng làm gì. Chọn 'visiting'."),
        ("There is no use ___ about the weather.", "complaining", ["to complain", "complain", "complained"],
         "'There is no use + V-ing' = chẳng ích gì khi làm gì. Chọn 'complaining'."),
        ("She has difficulty ___ new words.", "remembering", ["to remember", "remember", "remembered"],
         "'Have difficulty + V-ing' = gặp khó khăn khi làm gì. Chọn 'remembering'."),
    ]
    for prompt, correct, dists, expl in verb_patterns:
        G.append(mcq(prompt, correct, dists, expl, T))

    # --- 16. Giới từ đi kèm tính từ/động từ
    prep_patterns = [
        ("She is interested ___ learning Japanese.", "in", ["on", "at", "for"], "interested in = quan tâm/thích thú với."),
        ("He is very good ___ mathematics.", "at", ["in", "on", "for"], "good at = giỏi về môn/kỹ năng."),
        ("She is responsible ___ training new staff.", "for", ["of", "with", "to"], "responsible for = chịu trách nhiệm về."),
        ("Success depends ___ hard work and patience.", "on", ["in", "at", "from"], "depend on = phụ thuộc vào."),
        ("The team consists ___ ten members.", "of", ["in", "with", "from"], "consist of = gồm có."),
        ("He succeeded ___ passing the difficult exam.", "in", ["on", "at", "for"], "succeed in + V-ing = thành công trong việc."),
        ("Nothing can prevent us ___ reaching our goal.", "from", ["to", "for", "with"], "prevent somebody from doing = ngăn ai làm gì."),
        ("She accused him ___ lying to her.", "of", ["for", "with", "about"], "accuse somebody of doing = buộc tội ai làm gì."),
        ("I congratulated her ___ winning the prize.", "on", ["for", "with", "about"], "congratulate somebody on doing = chúc mừng ai về việc."),
        ("He is afraid ___ making mistakes.", "of", ["from", "with", "for"], "afraid of + V-ing/danh từ = sợ."),
        ("She is proud ___ her daughter's achievement.", "of", ["for", "with", "about"], "proud of = tự hào về."),
        ("This book is different ___ the one I read before.", "from", ["with", "of", "by"], "different from = khác với."),
        ("He apologised ___ being late.", "for", ["of", "with", "to"], "apologise for doing = xin lỗi vì đã làm gì."),
        ("She is married ___ a doctor.", "to", ["with", "for", "by"], "be married to = kết hôn với."),
        ("I am looking forward ___ seeing you again.", "to", ["for", "with", "at"], "look forward to + V-ing = mong chờ (to ở đây là giới từ)."),
        ("He is capable ___ solving complex problems.", "of", ["for", "with", "in"], "capable of + V-ing = có khả năng làm gì."),
        ("She insisted ___ paying for the meal.", "on", ["in", "for", "with"], "insist on + V-ing = khăng khăng làm gì."),
        ("They blamed the driver ___ the accident.", "for", ["of", "with", "on"], "blame somebody for something = đổ lỗi cho ai về việc gì."),
        ("He is famous ___ his paintings of the countryside.", "for", ["with", "of", "by"], "famous for = nổi tiếng về."),
        ("She is tired ___ waiting for the bus every day.", "of", ["from", "with", "for"], "be tired of + V-ing = chán ngấy việc gì."),
    ]
    for prompt, correct, dists, note in prep_patterns:
        G.append(mcq(prompt, correct, dists,
                     f"Cụm cố định: {note} Giới từ đúng là '{correct}'; các giới từ còn lại không đi với từ này trong nghĩa trên, "
                     "đây là dạng câu kiểm tra collocation giới từ thường gặp trong đề chuyên.", T))

    return G


def grammar_pool_c():
    G = []
    T = "Ngữ pháp nâng cao"

    items = [
        # Câu tường thuật
        ("She said that she ___ busy at that time.", "was", ["is", "will be", "be"],
         "Tường thuật lời nói quá khứ: động từ lùi thì (am/is -> was) và 'now' đổi thành 'at that time'. Chọn 'was'."),
        ("He asked me where I ___ then.", "lived", ["did live", "do live", "live in"],
         "Câu hỏi tường thuật dùng trật tự câu trần thuật và lùi thì: where I lived. Không đảo 'did' lên trước chủ ngữ."),
        ("She asked ___ I could help her with the luggage.", "if", ["that", "what", "how much"],
         "Câu hỏi Yes/No tường thuật dùng 'if/whether' + mệnh đề trần thuật. Ở đây chọn 'if'."),
        ("He told us ___ make so much noise.", "not to", ["to not make", "not make", "did not make"],
         "Mệnh lệnh phủ định tường thuật: told somebody not to do something. Chọn 'not to'."),
        ("She said she ___ the film the night before.", "had seen", ["sees", "will see", "see"],
         "Hành động xảy ra trước lúc nói trong quá khứ nên lùi thành quá khứ hoàn thành 'had seen'; 'last night' đổi thành 'the night before'."),
        ("He asked her ___ she had finished the report.", "whether", ["that", "what", "did"],
         "Câu hỏi Yes/No tường thuật dùng whether/if, sau đó là trật tự trần thuật 'she had finished'. Chọn 'whether'."),
        # Tương lai hoàn thành / tiếp diễn
        ("By 2030, they ___ the new bridge.", "will have completed", ["complete", "completed", "are complete"],
         "'By + mốc tương lai' dùng tương lai hoàn thành will have + phân từ để nói việc sẽ xong trước mốc đó. Chọn 'will have completed'."),
        ("At this time tomorrow, we ___ over the Pacific Ocean.", "will be flying", ["fly", "flew", "have fly"],
         "Hành động đang diễn ra tại một thời điểm xác định trong tương lai dùng tương lai tiếp diễn will be + V-ing. Chọn 'will be flying'."),
        ("By the time you arrive, I ___ dinner.", "will have cooked", ["cook", "cooked", "am cook"],
         "Việc nấu xong trước khi bạn đến: tương lai hoàn thành 'will have cooked'."),
        ("This time next week, she ___ her final exam.", "will be taking", ["is take", "took", "take"],
         "Thời điểm cụ thể tuần sau, hành động đang diễn ra: tương lai tiếp diễn 'will be taking'."),
        # Unless / provided / in case
        ("Take an umbrella in case it ___.", "rains", ["will rain", "rained", "rain"],
         "Sau 'in case' (phòng khi) dùng hiện tại đơn cho tương lai, không dùng will. Chọn 'rains'."),
        ("Provided that you ___ early, you can join the trip.", "arrive", ["will arrive", "arrived", "arriving"],
         "'Provided that' = miễn là, mệnh đề điều kiện dùng hiện tại đơn. Chọn 'arrive'."),
        ("I will not go unless you ___ with me.", "come", ["will come", "came", "coming"],
         "'Unless' = if...not; mệnh đề unless dùng hiện tại đơn cho tương lai. Chọn 'come'."),
        ("As long as you ___ hard, you will make progress.", "work", ["will work", "worked", "working"],
         "'As long as' = miễn là; điều kiện hiện tại đơn 'work', kết quả will. Không dùng will trong mệnh đề điều kiện."),
        ("Write it down in case you ___.", "forget", ["will forget", "forgot", "forgetting"],
         "Sau 'in case' dùng hiện tại đơn: 'forget'. Đây là cấu trúc phòng ngừa rất hay thi."),
        ("Unless it ___ tomorrow, we will have a picnic.", "rains", ["will rain", "rained", "rain"],
         "Mệnh đề unless dùng hiện tại đơn dù nói về ngày mai. Chọn 'rains'."),
        # So / such / too / enough
        ("It was ___ a difficult question that nobody could answer it.", "such", ["so", "too", "very"],
         "Cấu trúc such + a/an + tính từ + danh từ + that. Có danh từ 'question' nên dùng 'such', không dùng 'so'."),
        ("The question was ___ difficult that nobody could answer it.", "so", ["such", "too", "enough"],
         "Cấu trúc so + tính từ + that (không có danh từ ngay sau). Chọn 'so'."),
        ("He is too young ___ drive a car.", "to", ["for", "that", "so"],
         "Too + tính từ + to-infinitive = quá... đến nỗi không thể. Chọn 'to'."),
        ("She is old enough ___ travel alone.", "to", ["for", "that", "so"],
         "Tính từ + enough + to-infinitive = đủ... để làm gì. Chọn 'to'."),
        ("There were ___ many people that we could not find a seat.", "so", ["such", "too much", "very much"],
         "So + many/much/few/little + danh từ + that. Chọn 'so many'."),
        ("He speaks English well ___.", "enough", ["too", "such", "so"],
         "Trạng từ + enough đứng sau trạng từ: well enough. Chọn 'enough'."),
        # Câu hỏi đuôi
        ("She rarely visits her hometown, ___?", "does she", ["doesn't she", "is she", "didn't she"],
         "'Rarely' mang nghĩa phủ định nên câu hỏi đuôi phải khẳng định: does she?"),
        ("Let's go for a walk, ___?", "shall we", ["will we", "do we", "are we"],
         "Câu đề nghị 'Let's...' có câu hỏi đuôi cố định 'shall we?'"),
        ("I am late again, ___?", "aren't I", ["amn't I", "isn't I", "don't I"],
         "Trường hợp đặc biệt: I am..., aren't I? Đây là dạng chuẩn duy nhất."),
        ("Nobody called while I was out, ___?", "did they", ["didn't they", "does he", "wasn't it"],
         "'Nobody' phủ định và chỉ người (they) nên đuôi khẳng định quá khứ: did they?"),
        ("You have finished your homework, ___?", "haven't you", ["have you", "didn't you", "don't you"],
         "Mệnh đề chính hiện tại hoàn thành khẳng định nên đuôi phủ định cùng trợ động từ: haven't you?"),
        ("He hardly ever complains, ___?", "does he", ["doesn't he", "is he", "did he"],
         "'Hardly ever' mang nghĩa phủ định nên đuôi khẳng định: does he?"),
        # Despite / although
        ("Despite ___ tired, she continued working.", "being", ["be", "was", "is"],
         "Despite + danh từ/V-ing. Chọn 'being tired'; sau despite không dùng mệnh đề có động từ chia thì."),
        ("Although it ___ heavily, the match continued.", "rained", ["rain", "raining", "rains"],
         "Although + mệnh đề đầy đủ (chủ ngữ + động từ chia thì). Quá khứ nên 'rained'."),
        ("In spite of ___ hard, he failed the exam.", "studying", ["study", "studied", "studies"],
         "In spite of + V-ing/danh từ. Chọn 'studying'."),
        ("___ the bad weather, we enjoyed the trip.", "Despite", ["Although", "Because", "Unless"],
         "Sau chỗ trống là cụm danh từ 'the bad weather' nên dùng Despite/In spite of, không dùng Although (cần mệnh đề)."),
        # Mục đích
        ("He studied hard so that he ___ pass the entrance exam last year.", "could", ["can", "will can", "cans"],
         "Mệnh đề mục đích quá khứ: so that + chủ ngữ + could + động từ nguyên thể. Chọn 'could'."),
        ("She spoke slowly in order ___ everyone could understand.", "that", ["to", "for", "so as"],
         "'In order that' + mệnh đề chỉ mục đích. Chọn 'that'. Khác 'in order to' + động từ nguyên thể."),
        ("He left early ___ catch the first train.", "so as to", ["so that to", "in order that", "for to"],
         "Chỉ mục đích với cùng chủ ngữ: so as to/in order to + động từ nguyên thể. Chọn 'so as to'."),
        # Wish / if only / as if / it's time
        ("If only I ___ earlier, I would not have missed the train.", "had left", ["leave", "leaves", "will leave"],
         "If only + quá khứ hoàn thành tiếc nuối việc quá khứ. Chọn 'had left'."),
        ("He talks as if he ___ everything, but in fact he knows very little.", "knew", ["knows", "know", "will know"],
         "As if + quá khứ đơn cho điều không thật ở hiện tại. Chọn 'knew'."),
        ("She looked as though she ___ a ghost.", "had seen", ["sees", "see", "will see"],
         "As though + quá khứ hoàn thành khi việc tưởng tượng xảy ra trước lúc nhìn. Chọn 'had seen'."),
        ("It is time we ___ home; it is getting dark.", "went", ["goes", "going", "gone"],
         "It's time + chủ ngữ + quá khứ đơn (giả định) = đã đến lúc phải làm. Chọn 'went'."),
        # So / neither echo
        ("She can swim very well, and so ___ I.", "can", ["do", "am", "will"],
         "Đồng tình khẳng định: so + trợ động từ + chủ ngữ, trợ động từ khớp với câu trước (can). Chọn 'can'."),
        ("I do not like horror films, and neither ___ he.", "does", ["do", "is", "has"],
         "Đồng tình phủ định: neither + trợ động từ + chủ ngữ. Câu trước dùng do not, chủ ngữ he nên 'does'."),
        ("He has visited Paris, and so ___ his sister.", "has", ["does", "is", "did"],
         "Trợ động từ trong câu đồng tình phải khớp thì hiện tại hoàn thành: so has his sister."),
        ("They did not come to the party, and neither ___ we.", "did", ["do", "are", "have"],
         "Câu trước quá khứ phủ định did not nên câu đồng tình dùng 'neither did we'."),
        # Hiện tại hoàn thành / quá khứ hoàn thành
        ("She ___ in this city since 2020.", "has lived", ["lived", "lives", "live"],
         "'Since + mốc thời gian' dùng hiện tại hoàn thành. Chọn 'has lived'."),
        ("By the time we arrived, the film ___ already started.", "had", ["has", "is", "does"],
         "Hành động xảy ra trước một mốc quá khứ dùng quá khứ hoàn thành had + phân từ. Chọn 'had'."),
        ("I have just ___ my homework.", "finished", ["finish", "finishes", "finishing"],
         "Hiện tại hoàn thành: have + phân từ quá khứ. Chọn 'finished'."),
        ("She ___ here for ten years before she moved abroad.", "had worked", ["works", "will work", "work"],
         "Khoảng thời gian trước một việc quá khứ khác (moved) dùng quá khứ hoàn thành 'had worked'."),
        # Used to / be used to
        ("She is used to ___ up early every morning.", "getting", ["get", "got", "gets"],
         "Be used to + V-ing = quen với việc gì (to là giới từ). Chọn 'getting'."),
        ("He used to ___ football when he was young.", "play", ["playing", "played", "plays"],
         "Used to + động từ nguyên thể = đã từng (thói quen quá khứ nay không còn). Chọn 'play'."),
        ("It took her months to get used to ___ in a big city.", "living", ["live", "lived", "lives"],
         "Get used to + V-ing = dần quen với. Chọn 'living'."),
        # Nghĩa vụ / không cần
        ("You ___ smoke in the hospital; it is strictly forbidden.", "mustn't", ["don't have to", "needn't", "won't have to"],
         "'Mustn't' = cấm, không được phép. Khác 'don't have to/needn't' = không cần thiết. Chọn 'mustn't'."),
        ("You ___ bring food; lunch will be provided.", "don't have to", ["mustn't", "can't", "shouldn't have"],
         "'Don't have to' = không cần phải (nhưng được phép). Chọn 'don't have to'."),
        ("Students ___ wear uniforms on Fridays; it is optional.", "don't have to", ["mustn't", "can't", "mustn't have"],
         "Optional = không bắt buộc nên dùng 'don't have to', không phải cấm 'mustn't'."),
        ("He ___ have hurried; the meeting started late anyway, but he did rush.", "needn't", ["mustn't", "can't", "won't"],
         "Needn't have + phân từ = đã làm việc không cần thiết. Chọn 'needn't'."),
        # No matter / whatever / whether
        ("No matter ___ hard he tries, he cannot solve it.", "how", ["what", "which", "when"],
         "No matter how + tính từ/trạng từ = dù... đến đâu. Chọn 'how'."),
        ("___ happens, stay calm and think clearly.", "Whatever", ["However", "Whenever", "Whoever"],
         "'Whatever happens' = dù chuyện gì xảy ra. Chọn 'Whatever'."),
        ("I do not know ___ he will come or not.", "whether", ["that", "what", "which"],
         "Whether...or not dùng trong mệnh đề danh từ chỉ sự lựa chọn. Chọn 'whether'."),
        ("___ you go, I will follow you.", "Wherever", ["However", "Whatever", "Whoever"],
         "'Wherever' = bất cứ nơi nào. Chọn 'Wherever'."),
        # Trật tự tính từ
        ("She bought a ___ table for the dining room.", "beautiful old wooden", ["wooden old beautiful", "old beautiful wooden", "beautiful wooden old"],
         "Trật tự tính từ: quan điểm (beautiful) -> tuổi (old) -> chất liệu (wooden) -> danh từ. Chọn 'beautiful old wooden'."),
        ("He lives in a ___ house near the lake.", "small modern brick", ["brick modern small", "modern small brick", "small brick modern"],
         "Trật tự: kích thước (small) -> tuổi/phong cách (modern) -> chất liệu (brick). Chọn 'small modern brick'."),
        ("She wore a ___ dress to the party.", "lovely long red", ["red long lovely", "long lovely red", "lovely red long"],
         "Trật tự: quan điểm (lovely) -> kích thước/độ dài (long) -> màu (red). Chọn 'lovely long red'."),
        # Prefer / would rather / had better
        ("I prefer tea ___ coffee.", "to", ["than", "from", "with"],
         "Prefer something to something (dùng 'to', không dùng 'than'). Chọn 'to'."),
        ("You had better ___ a doctor about that cough.", "see", ["to see", "seeing", "saw"],
         "Had better + động từ nguyên thể không to (khuyên mạnh). Chọn 'see'."),
        ("She would rather ___ at home tonight.", "stay", ["to stay", "staying", "stayed"],
         "Would rather + động từ nguyên thể không to. Chọn 'stay'."),
        # Động từ tri giác / liên kết
        ("The soup tastes ___; did you add enough salt?", "delicious", ["deliciously", "deliciousness", "delight"],
         "Sau động từ liên kết taste/look/feel/smell dùng tính từ, không dùng trạng từ. Chọn 'delicious'."),
        ("She looks ___ in that blue dress.", "beautiful", ["beautifully", "beauty", "beautify"],
         "Look + tính từ miêu tả chủ ngữ. Chọn 'beautiful'."),
        ("I feel ___ today; I think I am getting ill.", "terrible", ["terrifying", "terror", "terrify"],
         "Feel + tính từ chỉ trạng thái của người nói. Chọn 'terrible'."),
        # Đảo ngữ so/such, lest
        ("So tired ___ that she fell asleep at her desk.", "was she", ["she was", "did she tired", "she is"],
         "Đảo ngữ nhấn mạnh: So + tính từ + trợ động từ + chủ ngữ + that... Chọn 'was she'."),
        ("Such ___ his anger that nobody dared to speak.", "was", ["were", "is being", "be"],
         "Đảo ngữ: Such + be + chủ ngữ số ít + that... Chọn 'was'."),
        ("He whispered lest he ___ the baby.", "wake", ["woke", "to wake", "waking"],
         "Lest + chủ ngữ + động từ nguyên thể (hoặc should + nguyên thể) = kẻo, sợ rằng. Chọn 'wake'."),
        # Suy đoán hiện tại
        ("She ___ be at home; all the lights are off.", "can't", ["must", "should have", "will have"],
         "Suy đoán phủ định hiện tại gần như chắc chắn: can't be. Đèn tắt nên chắc hẳn cô ấy không ở nhà."),
        ("He ___ be tired after such a long journey.", "must", ["can't", "mustn't have", "needn't"],
         "Suy đoán khẳng định gần như chắc chắn ở hiện tại: must be tired."),
        ("They ___ be on holiday; their house has been empty for a week.", "might", ["can't have been", "mustn't", "needn't"],
         "Suy đoán có thể (không chắc) dùng might/may/could. Chọn 'might'."),
        # Bị động với modal / nguyên thể
        ("This problem must ___ immediately.", "be solved", ["solve", "solved", "solving"],
         "Bị động với modal: must be + phân từ quá khứ. Chọn 'be solved'."),
        ("The report needs ___ before Friday.", "to be finished", ["finish", "finished", "to finishing"],
         "Need + to be + phân từ (bị động) khi chủ ngữ là vật được tác động. Chọn 'to be finished'."),
        ("There is a lot of work ___ today.", "to be done", ["do", "done", "doing"],
         "Cấu trúc there is + danh từ + to be + phân từ chỉ việc cần được làm. Chọn 'to be done'."),
        # Mệnh đề quan hệ rút gọn
        ("The students ___ in the library are preparing for the exam.", "studying", ["study", "studied", "to studying"],
         "Rút gọn mệnh đề quan hệ chủ động bằng V-ing: students studying in the library. Chọn 'studying'."),
        ("The house ___ last year belongs to a famous singer.", "built", ["building", "build", "to building"],
         "Rút gọn bị động bằng phân từ quá khứ: the house built last year. Chọn 'built'."),
        ("Anyone ___ to join the club should sign here.", "wishing", ["wish", "wished", "to wishing"],
         "Rút gọn chủ động: anyone wishing to join = anyone who wishes to join. Chọn 'wishing'."),
        # Câu hỏi gián tiếp / nhấn mạnh do
        ("Can you tell me where the station ___?", "is", ["is it", "does be", "be"],
         "Câu hỏi gián tiếp dùng trật tự trần thuật: where the station is. Không đảo trợ động từ."),
        ("I do ___ your help; thank you very much.", "appreciate", ["appreciates", "appreciated", "appreciating"],
         "Nhấn mạnh khẳng định: do/does/did + động từ nguyên thể. Chọn 'appreciate'."),
        ("She did ___ me yesterday, but I was out.", "call", ["called", "calls", "calling"],
         "Did nhấn mạnh + động từ nguyên thể. Chọn 'call'."),
        # Đại từ phản thân / each other
        ("The two friends looked at ___ in surprise, neither believing the other.", "each other", ["themselves", "them", "himself"],
         "Hai người nhìn nhau dùng 'each other'. Chọn 'each other'."),
        ("She taught ___ to play the guitar.", "herself", ["her", "she", "hers"],
         "Chủ ngữ và tân ngữ cùng một người dùng đại từ phản thân 'herself'."),
        ("Help ___ to some cake, please.", "yourself", ["you", "yours", "your"],
         "Mời ai tự lấy dùng 'Help yourself to...'. Chọn 'yourself'."),
        # Từ nối nâng cao
        ("He was tired; ___, he finished the work on time.", "nevertheless", ["therefore", "moreover", "otherwise"],
         "'Nevertheless' = tuy nhiên, nối hai ý tương phản. Chọn 'nevertheless'."),
        ("She studied hard; ___, she passed with high marks.", "therefore", ["however", "nevertheless", "otherwise"],
         "'Therefore' = do đó, chỉ kết quả. Chọn 'therefore'."),
        ("Hurry up; ___, we will miss the train.", "otherwise", ["therefore", "moreover", "however"],
         "'Otherwise' = nếu không thì. Chọn 'otherwise'."),
        ("The hotel was expensive; ___, the service was excellent.", "however", ["therefore", "otherwise", "moreover"],
         "'However' = tuy nhiên, tương phản đắt nhưng dịch vụ tốt. Chọn 'however'."),
        ("He speaks three languages; ___, he is learning a fourth.", "moreover", ["however", "otherwise", "therefore"],
         "'Moreover' = hơn nữa, bổ sung thông tin cùng hướng. Chọn 'moreover'."),
        # Only if / only when đảo ngữ
        ("Only if you study hard ___ pass the exam.", "will you", ["you will", "you did", "will you to"],
         "Only if ở đầu câu kéo theo đảo ngữ mệnh đề chính: will you pass. Chọn 'will you'."),
        ("Only when the rain stopped ___ go out.", "could we", ["we could", "we can", "could we to"],
         "Only when... + đảo ngữ quá khứ: could we go out. Chọn 'could we'."),
        # Giả định với suggest/important đã có; thêm demand dạng be
        ("It is important that everyone ___ on time tomorrow.", "be", ["is", "was", "being"],
         "Thức giả định sau It is important that...: động từ 'be' không chia. Chọn 'be'."),
    ]
    for prompt, correct, dists, expl in items:
        G.append(mcq(prompt, correct, dists, expl, T))
    return G


# ============================================================ COLLOCATION
# (câu, đáp án, 3 lựa chọn sai, cụm đầy đủ, nghĩa tiếng Việt)

PHRASAL = [
    ("She came ___ a brilliant idea during the meeting.", "up with", ["up to", "down with", "out of"], "come up with", "nghĩ ra (ý tưởng/giải pháp)"),
    ("I cannot put ___ this noise any longer.", "up with", ["up to", "down with", "out of"], "put up with", "chịu đựng"),
    ("We are looking forward ___ your visit next month.", "to", ["for", "at", "with"], "look forward to", "mong chờ"),
    ("It took him months to get ___ his illness.", "over", ["up", "off", "away"], "get over", "hồi phục/vượt qua (bệnh, cú sốc)"),
    ("We have run ___ sugar; please buy some more.", "out of", ["up with", "down with", "into"], "run out of", "hết, cạn"),
    ("She takes ___ her mother in both looks and character.", "after", ["over", "up", "off"], "take after", "giống (người thân)"),
    ("They called ___ the match because of heavy rain.", "off", ["up", "out", "on"], "call off", "hủy bỏ"),
    ("Scientists carried ___ research on the new medicine.", "out", ["up", "off", "away"], "carry out", "tiến hành, thực hiện"),
    ("I came ___ an old photograph while cleaning the drawer.", "across", ["up with", "down with", "out of"], "come across", "tình cờ gặp/tìm thấy"),
    ("You should cut down ___ sugar to stay healthy.", "on", ["off", "up", "out"], "cut down on", "giảm bớt"),
    ("He finds it hard to deal ___ stress at work.", "with", ["for", "about", "of"], "deal with", "xử lý, đối phó với"),
    ("She dropped ___ of university after one year.", "out", ["off", "up", "away"], "drop out of", "bỏ học"),
    ("Can you figure ___ how to open this box?", "out", ["up", "off", "away"], "figure out", "tìm ra cách/hiểu ra"),
    ("Fill ___ the blanks with suitable words.", "in", ["up", "out", "off"], "fill in", "điền vào (chỗ trống)"),
    ("She gets ___ well with all her classmates.", "along", ["up", "off", "away"], "get along with", "hòa thuận với"),
    ("We need to get rid ___ these old newspapers.", "of", ["from", "with", "off"], "get rid of", "loại bỏ, vứt bỏ"),
    ("He gave ___ smoking last year for his health.", "up", ["off", "out", "away"], "give up", "từ bỏ (thói quen)"),
    ("Please hand ___ your homework before Friday.", "in", ["up", "off", "out"], "hand in", "nộp (bài tập)"),
    ("It is hard to keep up ___ the rapid changes in technology.", "with", ["to", "for", "of"], "keep up with", "theo kịp"),
    ("Who will look ___ the baby while you are away?", "after", ["for", "up", "into"], "look after", "chăm sóc, trông nom"),
    ("The police are looking ___ the cause of the fire.", "into", ["after", "up", "for"], "look into", "điều tra, xem xét"),
    ("Look ___ the word in the dictionary if you do not know it.", "up", ["after", "into", "for"], "look up", "tra cứu (từ điển)"),
    ("He made ___ an excuse for being late.", "up", ["out", "off", "away"], "make up", "bịa ra (lý do/câu chuyện)"),
    ("She picked ___ the heavy box from the floor.", "up", ["out", "off", "away"], "pick up", "nhấc lên, nhặt lên"),
    ("The teacher pointed ___ the mistake in my essay.", "out", ["up", "off", "away"], "point out", "chỉ ra"),
    ("They put ___ the meeting until next week.", "off", ["up", "out", "away"], "put off", "hoãn lại"),
    ("I ran ___ an old friend at the airport yesterday.", "into", ["up with", "out of", "down with"], "run into", "tình cờ gặp"),
    ("She set ___ her own company at the age of twenty-five.", "up", ["off", "out", "away"], "set up", "thành lập, dựng lên"),
    ("He did not show ___ for the meeting this morning.", "up", ["off", "out", "away"], "show up", "xuất hiện, có mặt"),
    ("We need to sort ___ this problem before it gets worse.", "out", ["up", "off", "away"], "sort out", "giải quyết, sắp xếp ổn thỏa"),
    ("Her bright dress made her stand ___ from the crowd.", "out", ["up", "off", "away"], "stand out", "nổi bật"),
    ("She took ___ extra responsibility at work.", "on", ["up", "off", "out"], "take on", "đảm nhận (trách nhiệm/công việc)"),
    ("A large company took ___ the small family business.", "over", ["up", "off", "out"], "take over", "tiếp quản, thâu tóm"),
    ("He took ___ photography as a hobby last year.", "up", ["on", "off", "out"], "take up", "bắt đầu (sở thích/môn học)"),
    ("She turned ___ the job offer because the salary was low.", "down", ["up", "off", "out"], "turn down", "từ chối (lời đề nghị)"),
    ("The caterpillar will turn ___ a butterfly.", "into", ["up", "off", "out"], "turn into", "biến thành"),
    ("The party turned ___ to be a great success.", "out", ["up", "off", "down"], "turn out", "hóa ra, kết quả là"),
    ("He turned ___ unexpectedly at our house last night.", "up", ["down", "off", "out"], "turn up", "xuất hiện bất ngờ"),
    ("She worked ___ the answer to the maths problem.", "out", ["up", "off", "away"], "work out", "tìm ra (đáp án/giải pháp)"),
    ("Our car broke ___ on the way to the beach.", "down", ["up", "off", "out"], "break down", "hỏng (máy móc/xe)"),
    ("The new law brought ___ many changes in education.", "about", ["up", "back", "out"], "bring about", "gây ra, mang lại (thay đổi)"),
    ("We checked ___ at the hotel at noon.", "in", ["up", "off", "out"], "check in", "làm thủ tục nhận phòng/đăng ký đến"),
    ("She came down ___ flu and stayed in bed.", "with", ["up with", "out of", "into"], "come down with", "mắc (bệnh nhẹ)"),
    ("You can always count ___ her to help you.", "on", ["for", "with", "of"], "count on", "tin cậy, trông cậy vào"),
    ("The school did away ___ the old rule last year.", "with", ["for", "about", "of"], "do away with", "bãi bỏ, loại bỏ"),
    ("He ended ___ in hospital after the accident.", "up", ["off", "out", "away"], "end up", "cuối cùng rơi vào (tình trạng/nơi)"),
    ("She fell ___ with her studies because of illness.", "behind", ["for", "out", "apart"], "fall behind", "tụt lại phía sau, chậm tiến độ"),
    ("Do not fall ___ his tricks; he is not honest.", "for", ["behind", "out", "apart"], "fall for", "mắc lừa, bị lừa"),
    ("The two friends fell ___ over a small misunderstanding.", "out", ["for", "behind", "apart"], "fall out", "cãi nhau, bất hòa"),
    ("We need to get away ___ the noisy city for a few days.", "from", ["with", "of", "off"], "get away from", "thoát khỏi, rời xa"),
    ("It is hard to get ___ on such a small salary.", "by", ["up", "off", "away"], "get by", "xoay xở sống qua ngày"),
    ("She got ___ the exam with high marks.", "through", ["over", "away", "up"], "get through", "vượt qua (kỳ thi/giai đoạn khó)"),
    ("He gave ___ his old clothes to charity.", "away", ["up", "off", "out"], "give away", "cho đi, tặng đi"),
    ("She refused to give ___ to pressure from her colleagues.", "in", ["up", "off", "out"], "give in", "nhượng bộ, chịu thua"),
    ("The alarm clock went ___ at six this morning.", "off", ["up", "out", "away"], "go off", "reo, nổ, phát ra tiếng"),
    ("Please go ___ your notes before the test.", "over", ["up", "off", "away"], "go over", "ôn lại, xem lại kỹ"),
    ("Teenagers like to hang ___ with their friends at weekends.", "out", ["up", "off", "away"], "hang out", "đi chơi, tụ tập"),
    ("The accident held ___ traffic for two hours.", "up", ["off", "out", "away"], "hold up", "làm chậm, cản trở"),
    ("They knocked ___ the old building to build a park.", "down", ["up", "off", "out"], "knock down", "phá dỡ, đánh đổ"),
    ("Do not leave ___ any important details in your report.", "out", ["up", "off", "away"], "leave out", "bỏ sót, không đưa vào"),
    ("I promised to help, so I will not let you ___.", "down", ["up", "off", "out"], "let down", "làm ai thất vọng"),
    ("He looks down ___ people who are poorer than him.", "on", ["for", "up", "into"], "look down on", "coi thường"),
    ("Watch ___ for cars when you cross the street.", "out", ["up", "off", "away"], "watch out", "cẩn thận, coi chừng"),
    ("I cannot make ___ his handwriting; it is too messy.", "out", ["up", "off", "away"], "make out", "đọc/hiểu được (chữ viết mờ)"),
    ("She often mixes ___ the names of the twins.", "up", ["out", "off", "away"], "mix up", "nhầm lẫn"),
    ("Let us move ___ to the next topic.", "on", ["up", "off", "away"], "move on", "chuyển sang (chủ đề/giai đoạn khác)"),
    ("He passed ___ because of the heat and had to sit down.", "out", ["up", "off", "away"], "pass out", "ngất xỉu"),
    ("She paid ___ the loan within two years.", "back", ["up", "off", "out"], "pay back", "trả lại (tiền vay)"),
    ("Please put ___ your toys before dinner.", "away", ["up", "off", "out"], "put away", "cất đi, dọn đi"),
    ("Firefighters put ___ the fire in an hour.", "out", ["up", "off", "away"], "put out", "dập tắt (lửa)"),
    ("He put ___ the puzzle in only ten minutes.", "together", ["up", "off", "away"], "put together", "lắp ráp, ghép lại"),
    ("The dog ran away ___ home during the storm.", "from", ["with", "of", "off"], "run away from", "bỏ chạy khỏi"),
    ("She is saving ___ for a new bicycle.", "up", ["off", "out", "away"], "save up", "tiết kiệm dần"),
    ("Tickets for the concert sold ___ in one day.", "out", ["up", "off", "away"], "sell out", "bán hết"),
    ("We set ___ early in the morning to avoid traffic.", "off", ["up", "out", "away"], "set off", "khởi hành"),
    ("After years of travelling, he settled ___ in a small town.", "down", ["up", "off", "out"], "settle down", "ổn định cuộc sống, định cư"),
    ("The factory shut ___ because of financial problems.", "down", ["up", "off", "out"], "shut down", "đóng cửa, ngừng hoạt động"),
    ("She signed ___ for a cooking course.", "up", ["off", "out", "away"], "sign up for", "đăng ký tham gia"),
    ("Please speak ___ so that everyone can hear you.", "up", ["off", "out", "away"], "speak up", "nói to lên, lên tiếng"),
    ("True friends stand ___ you in difficult times.", "by", ["for", "up", "out"], "stand by", "ủng hộ, sát cánh bên"),
    ("In this abbreviation, the letter 'U' stands ___ 'United'.", "for", ["by", "up", "out"], "stand for", "là viết tắt của, đại diện cho"),
    ("He stayed ___ late to finish his essay.", "up", ["off", "out", "away"], "stay up", "thức khuya"),
    ("If you stick ___ your plan, you will succeed.", "to", ["for", "of", "on"], "stick to", "kiên trì bám theo (kế hoạch)"),
    ("Please switch ___ the lights when you leave.", "off", ["up", "out", "away"], "switch off", "tắt (thiết bị điện)"),
    ("He took ___ the old radio to see how it worked.", "apart", ["up", "off", "out"], "take apart", "tháo rời ra"),
    ("There was so much information that she could not take it all ___.", "in", ["up", "off", "out"], "take in", "tiếp thu, hiểu hết"),
    ("Let us talk ___ the problem before making a decision.", "over", ["up", "off", "away"], "talk over", "bàn bạc kỹ"),
    ("Think ___ the offer carefully before you accept it.", "over", ["up", "off", "away"], "think over", "suy nghĩ cân nhắc kỹ"),
    ("Do not throw ___ plastic bottles; recycle them.", "away", ["up", "off", "out"], "throw away", "vứt bỏ"),
    ("She tried ___ the dress to see if it fitted.", "on", ["up", "off", "out"], "try on", "thử (quần áo)"),
    ("The new method was tried ___ in several schools.", "out", ["up", "off", "away"], "try out", "thử nghiệm (phương pháp)"),
    ("We have used ___ all the paper in the printer.", "up", ["off", "out", "away"], "use up", "dùng hết"),
    ("His shoes wore ___ after years of walking.", "out", ["up", "off", "away"], "wear out", "mòn, hỏng do dùng lâu"),
    ("She is working ___ a new project this month.", "on", ["up", "off", "out"], "work on", "làm việc về (dự án)"),
    ("Please back ___ your files regularly to avoid losing data.", "up", ["off", "out", "away"], "back up", "sao lưu (dữ liệu)"),
    ("The old bridge was blown ___ during the war.", "up", ["off", "out", "away"], "blow up", "làm nổ tung"),
    ("She brushed ___ on her English before the interview.", "up", ["off", "out", "away"], "brush up on", "ôn lại, trau dồi lại"),
    ("Regular exercise builds ___ your confidence and strength.", "up", ["off", "out", "away"], "build up", "xây dựng, tăng dần"),
    ("Calm ___ and tell me what happened.", "down", ["up", "off", "out"], "calm down", "bình tĩnh lại"),
    ("I need to catch up ___ my classmates after being ill.", "with", ["to", "for", "of"], "catch up with", "bắt kịp, theo kịp"),
    ("The good news cheered her ___.", "up", ["off", "out", "away"], "cheer up", "làm vui lên, phấn chấn lên"),
    ("We cleaned ___ the classroom after the party.", "up", ["off", "out", "away"], "clean up", "dọn dẹp sạch"),
    ("Let us clear ___ this misunderstanding once and for all.", "up", ["off", "out", "away"], "clear up", "làm rõ, giải tỏa (hiểu lầm)"),
    ("The shop closed ___ because of rising rents.", "down", ["up", "off", "out"], "close down", "đóng cửa hẳn"),
    ("She came ___ a lot of criticism for her decision.", "under", ["up with", "down with", "out of"], "come under criticism", "bị chỉ trích, hứng chịu phê bình"),
    ("We finally came ___ a decision after long discussion.", "to", ["up with", "down with", "out of"], "come to a decision", "đi đến quyết định"),
    ("Cross ___ the wrong word and write the correct one.", "out", ["up", "off", "away"], "cross out", "gạch bỏ"),
    ("The electricity was cut ___ during the storm.", "off", ["up", "out", "away"], "cut off", "cắt (điện/nước), ngắt"),
    ("The noise died ___ after midnight.", "down", ["up", "off", "out"], "die down", "lắng xuống, giảm dần"),
    ("They drew ___ a plan for the new school.", "up", ["off", "out", "away"], "draw up", "soạn thảo, lập (kế hoạch)"),
    ("She dressed ___ for the wedding party.", "up", ["off", "out", "away"], "dress up", "ăn mặc đẹp/trang trọng"),
    ("We eat ___ at a small restaurant every Friday.", "out", ["up", "off", "away"], "eat out", "ăn ngoài hàng"),
    ("He must face up ___ his responsibilities.", "to", ["for", "with", "of"], "face up to", "đối mặt, chấp nhận (trách nhiệm)"),
    ("Their plan fell ___ because of lack of money.", "through", ["for", "out", "away"], "fall through", "thất bại, không thành (kế hoạch)"),
    ("She filled ___ the tank with petrol before the journey.", "up", ["in", "out", "off"], "fill up", "đổ đầy, làm đầy"),
    ("She found ___ the truth about the missing money.", "out", ["up", "off", "away"], "find out", "phát hiện ra, tìm ra"),
    ("He got away ___ cheating because nobody noticed.", "with", ["from", "of", "off"], "get away with", "thoát tội, làm sai mà không bị phạt"),
    ("It is time to get down ___ serious work.", "to", ["for", "with", "of"], "get down to", "bắt tay vào (việc nghiêm túc)"),
    ("She got ___ trouble for arriving late repeatedly.", "into", ["up", "off", "out"], "get into trouble", "gặp rắc rối"),
    ("The smell of smoke gave ___ the fire's location.", "away", ["up", "off", "out"], "give away", "làm lộ ra, tiết lộ"),
    ("The teacher gave ___ the worksheets to the class.", "out", ["up", "off", "away"], "give out", "phát, phân phát"),
    ("Never go back ___ your promise.", "on", ["up", "off", "out"], "go back on", "nuốt lời, không giữ (lời hứa)"),
    ("Prices have gone ___ since last year, so shopping is cheaper now.", "down", ["up", "off", "out"], "go down", "giảm xuống (giá)"),
    ("She went ___ for the singing competition.", "in", ["up", "off", "out"], "go in for", "tham gia (cuộc thi)"),
    ("He has grown ___ of his old shoes.", "out", ["up", "off", "away"], "grow out of", "lớn lên không vừa nữa, bỏ (thói quen)"),
    ("The teacher handed ___ the exam papers.", "out", ["up", "off", "away"], "hand out", "phát ra cho mọi người"),
    ("She handed ___ the money to the charity.", "over", ["up", "off", "away"], "hand over", "bàn giao, trao lại"),
    ("He hung ___ the phone before I could explain.", "up", ["off", "out", "away"], "hang up", "cúp máy"),
    ("She held ___ her tears during the sad film.", "back", ["up", "off", "out"], "hold back", "kìm lại, giữ lại"),
    ("Hold ___ the rope tightly.", "onto", ["up", "off", "out"], "hold onto", "nắm chặt lấy"),
    ("Keep ___ from the fire; it is dangerous.", "away", ["up", "off", "out"], "keep away from", "tránh xa"),
    ("They laid ___ many workers during the crisis.", "off", ["up", "out", "away"], "lay off", "cho nghỉ việc, sa thải tạm thời"),
    ("He lives ___ a small pension.", "on", ["up", "off", "out"], "live on", "sống dựa vào (thu nhập)"),
    ("The film did not live up ___ our expectations.", "to", ["for", "with", "of"], "live up to", "đáp ứng được (kỳ vọng)"),
    ("She locked ___ the house before leaving.", "up", ["off", "out", "away"], "lock up", "khóa chặt (nhà)"),
    ("He longed ___ his hometown while living abroad.", "for", ["to", "with", "of"], "long for", "khao khát, mong mỏi"),
    ("We looked ___ the museum for two hours.", "around", ["after", "into", "up"], "look around", "đi xem xung quanh"),
    ("She looks back ___ her childhood with happy memories.", "on", ["for", "up", "into"], "look back on", "nhớ lại, hồi tưởng"),
    ("I am looking ___ my keys; have you seen them?", "for", ["after", "up", "into"], "look for", "tìm kiếm"),
    ("He made ___ the door as soon as the bell rang.", "for", ["up", "off", "away"], "make for", "đi về phía"),
    ("Hard work will make up ___ lost time.", "for", ["to", "with", "of"], "make up for", "bù đắp cho"),
    ("Do not mess ___ your room again.", "up", ["off", "out", "away"], "mess up", "làm bừa bộn, làm hỏng"),
    ("He nodded ___ during the boring lecture.", "off", ["up", "out", "away"], "nod off", "ngủ gật"),
    ("Traditions are passed ___ from generation to generation.", "down", ["up", "off", "out"], "pass down", "truyền lại"),
    ("She passed ___ the message to her manager.", "on", ["up", "off", "away"], "pass on", "chuyển tiếp (thông tin)"),
    ("It took years to pay ___ all his debts.", "off", ["up", "out", "away"], "pay off", "trả hết (nợ)"),
    ("Stop picking ___ your younger brother.", "on", ["up", "off", "out"], "pick on", "bắt nạt, trêu chọc ai"),
    ("Work has piled ___ while I was on holiday.", "up", ["off", "out", "away"], "pile up", "chất đống, dồn lại"),
    ("The company played ___ the importance of the problem.", "down", ["up", "off", "out"], "play down", "giảm nhẹ, coi nhẹ"),
    ("The police pulled ___ the speeding car.", "over", ["up", "off", "out"], "pull over", "tấp xe vào lề, dừng xe"),
    ("She pulled ___ the illness thanks to good care.", "through", ["up", "off", "out"], "pull through", "qua khỏi (bệnh nặng)"),
    ("He put ___ some money every month for his children's education.", "aside", ["up", "off", "out"], "put aside", "để dành (tiền/thời gian)"),
    ("Please put ___ the book on the shelf.", "back", ["up", "off", "out"], "put back", "đặt lại chỗ cũ"),
    ("She put ___ a deposit on the flat.", "down", ["up", "off", "out"], "put down", "đặt cọc"),
    ("He put ___ a new idea at the meeting.", "forward", ["up", "off", "out"], "put forward", "đề xuất"),
    ("She put a lot of effort ___ the project.", "into", ["up", "off", "out"], "put effort into", "dồn công sức vào"),
    ("Prices have gone up; the shop put ___ its prices again.", "up", ["off", "out", "away"], "put up", "tăng (giá), dựng lên"),
    ("Read ___ the contract carefully before signing.", "over", ["up", "off", "away"], "read over", "đọc kỹ lại"),
    ("You can rely ___ him; he always keeps his word.", "on", ["for", "with", "of"], "rely on", "tin cậy vào"),
    ("This song reminds me ___ my childhood.", "of", ["for", "with", "to"], "remind somebody of", "làm ai nhớ đến"),
    ("Tourists were ripped ___ by dishonest taxi drivers.", "off", ["up", "out", "away"], "rip off", "chặt chém, lừa tiền"),
    ("She rolled ___ her sleeves and started washing dishes.", "up", ["off", "out", "away"], "roll up", "xắn (tay áo) lên"),
    ("Rub ___ the wrong answer with an eraser.", "out", ["up", "off", "away"], "rub out", "tẩy xóa"),
    ("The thief ran ___ the police but was caught.", "from", ["with", "of", "off"], "run from", "chạy trốn khỏi"),
    ("She is running ___ president of the student union.", "for", ["up", "off", "out"], "run for", "tranh cử"),
    ("We rehearsed the play; let us run ___ it once more.", "through", ["up", "off", "out"], "run through", "diễn tập lại, xem qua"),
    ("We went to the station to see ___ our guests.", "off", ["up", "out", "away"], "see off", "tiễn ai đi"),
    ("She saw ___ his lies immediately.", "through", ["up", "off", "out"], "see through", "nhìn thấu (lời nói dối)"),
    ("They sent ___ a doctor when the child became ill.", "for", ["up", "off", "out"], "send for", "cho gọi, mời đến"),
    ("She set ___ some time every day for reading.", "aside", ["up", "off", "out"], "set aside", "dành riêng (thời gian/tiền)"),
    ("The bad weather set ___ our building plans.", "back", ["up", "off", "out"], "set back", "làm chậm tiến độ"),
    ("They set ___ on their journey at dawn.", "out", ["up", "off", "away"], "set out", "khởi hành, bắt đầu hành trình"),
    ("Do not settle ___ less than you deserve.", "for", ["up", "off", "out"], "settle for", "chấp nhận (điều kém hơn mong muốn)"),
    ("He shook ___ his cold after a few days.", "off", ["up", "out", "away"], "shake off", "thoát khỏi, hết (bệnh nhẹ)"),
    ("Shop ___ before buying a computer to get the best price.", "around", ["up", "off", "out"], "shop around", "đi so giá nhiều nơi"),
    ("He likes to show ___ his new car.", "off", ["up", "out", "away"], "show off", "khoe khoang"),
    ("The machine speeds ___ the production process.", "up", ["off", "out", "away"], "speed up", "tăng tốc"),
    ("Please spell ___ the instructions clearly for beginners.", "out", ["up", "off", "away"], "spell out", "nói rõ ràng chi tiết"),
    ("The couple split ___ after ten years of marriage.", "up", ["off", "out", "away"], "split up", "chia tay, ly thân"),
    ("She stood ___ for the teacher who was ill.", "in", ["by", "for", "up"], "stand in for", "thay thế tạm thời cho ai"),
    ("You should stand up ___ your rights.", "for", ["by", "in", "out"], "stand up for", "bảo vệ, đấu tranh cho"),
    ("She stayed ___ from school because of flu.", "away", ["up", "off", "out"], "stay away", "vắng mặt, tránh xa"),
    ("He stepped ___ as director after twenty years.", "down", ["up", "off", "out"], "step down", "từ chức, rút lui"),
    ("The government stepped ___ efforts to reduce pollution.", "up", ["down", "off", "out"], "step up", "tăng cường"),
    ("She always sticks up ___ her friends.", "for", ["by", "in", "out"], "stick up for", "bênh vực, bảo vệ"),
    ("The speaker stirred ___ strong emotions in the audience.", "up", ["off", "out", "away"], "stir up", "khuấy động, gây ra"),
    ("To sum ___, the project was a great success.", "up", ["off", "out", "away"], "sum up", "tóm tắt, tổng kết"),
    ("The plane took ___ on time despite the fog.", "off", ["up", "on", "out"], "take off", "cất cánh; cởi (quần áo)"),
    ("She took ___ a loan to buy a house.", "out", ["up", "off", "on"], "take out", "vay (tiền), lấy ra"),
    ("Many students took part ___ the competition.", "in", ["on", "up", "off"], "take part in", "tham gia"),
    ("The festival takes ___ every spring.", "place", ["part", "care", "turn"], "take place", "diễn ra"),
    ("He quickly took ___ his new job and enjoyed it.", "to", ["up", "off", "on"], "take to", "thích ngay, quen nhanh với"),
    ("This sofa takes ___ too much space.", "up", ["off", "on", "out"], "take up", "chiếm (không gian/thời gian)"),
    ("Do not talk ___ to your parents like that.", "back", ["over", "off", "out"], "talk back", "cãi lại, nói hỗn"),
    ("She talked him ___ buying the expensive car.", "into", ["over", "off", "out"], "talk somebody into", "thuyết phục ai làm gì"),
    ("We talked her ___ of quitting her job.", "out", ["over", "off", "away"], "talk somebody out of", "can ngăn ai không làm gì"),
    ("He tore ___ the letter and threw it away.", "up", ["off", "out", "away"], "tear up", "xé vụn"),
    ("The twins look so alike that I cannot tell them ___.", "apart", ["up", "off", "out"], "tell apart", "phân biệt được"),
    ("The teacher told ___ the students for making noise.", "off", ["up", "out", "away"], "tell off", "mắng, quở trách"),
    ("She thought ___ to her school days with a smile.", "back", ["over", "off", "out"], "think back", "nhớ lại quá khứ"),
    ("Think ___ the problem from every angle before deciding.", "through", ["up", "off", "out"], "think through", "suy nghĩ thấu đáo"),
    ("He tied ___ the dog before going into the shop.", "up", ["off", "out", "away"], "tie up", "buộc, cột lại"),
    ("The report touched ___ several important issues.", "on", ["up", "off", "out"], "touch on", "đề cập đến"),
    ("Police tracked ___ the criminal after a long search.", "down", ["up", "off", "out"], "track down", "truy tìm được"),
    ("She turned ___ the job because it involved travelling.", "down", ["up", "off", "out"], "turn down", "từ chối"),
    ("Many visitors were turned ___ because the museum was full.", "away", ["up", "off", "out"], "turn away", "từ chối cho vào, đuổi đi"),
    ("Please turn ___ your homework by Friday.", "in", ["up", "off", "out"], "turn in", "nộp (bài)"),
    ("Turn ___ the page and continue reading.", "over", ["up", "off", "out"], "turn over", "lật sang (trang)"),
    ("She turned ___ her friend for advice.", "to", ["up", "off", "out"], "turn to", "tìm đến ai để nhờ giúp"),
    ("The waiter waited ___ our table all evening.", "on", ["for", "up", "out"], "wait on", "phục vụ (khách ở bàn)"),
    ("The medicine will ward ___ infection.", "off", ["up", "out", "away"], "ward off", "ngăn ngừa, đẩy lùi"),
    ("Athletes warm ___ before a race.", "up", ["off", "out", "away"], "warm up", "khởi động, làm nóng người"),
    ("The painkiller wore ___ after a few hours.", "off", ["up", "out", "away"], "wear off", "hết tác dụng dần"),
    ("Let us wind ___ the meeting; it is getting late.", "up", ["off", "out", "away"], "wind up", "kết thúc (cuộc họp)"),
    ("The species was wiped ___ by hunting.", "out", ["up", "off", "away"], "wipe out", "xóa sổ, tiêu diệt hoàn toàn"),
    ("He worked ___ his debt by doing extra jobs.", "off", ["up", "out", "away"], "work off", "làm việc để trả hết (nợ)"),
    ("She wrapped ___ the present in colourful paper.", "up", ["off", "out", "away"], "wrap up", "gói lại; kết thúc"),
    ("Write ___ your name and address here.", "down", ["up", "off", "out"], "write down", "ghi lại"),
    ("The car was written ___ after the accident.", "off", ["up", "out", "away"], "write off", "hỏng hoàn toàn, xóa sổ"),
]

COLLOCATIONS = [
    ("She had to ___ a difficult decision about her future.", "make", ["do", "have", "get"], "make a decision", "đưa ra quyết định"),
    ("He has ___ great progress in English this year.", "made", ["done", "had", "got"], "make progress", "tiến bộ"),
    ("Please ___ an effort to arrive on time.", "make", ["do", "have", "get"], "make an effort", "nỗ lực"),
    ("Everyone can ___ a mistake sometimes.", "make", ["do", "have", "get"], "make a mistake", "mắc lỗi"),
    ("The new product will ___ a lot of money for the company.", "make", ["do", "have", "get"], "make money", "kiếm tiền"),
    ("Do not ___ so much noise; the baby is sleeping.", "make", ["do", "have", "get"], "make noise", "gây ồn"),
    ("She ___ friends easily wherever she goes.", "makes", ["does", "has", "gets"], "make friends", "kết bạn"),
    ("Please ___ sure the door is locked.", "make", ["do", "have", "get"], "make sure", "đảm bảo chắc chắn"),
    ("Volunteers can ___ a real difference in the community.", "make", ["do", "have", "get"], "make a difference", "tạo nên sự khác biệt"),
    ("He always ___ excuses for being late.", "makes", ["does", "has", "gets"], "make excuses", "viện cớ"),
    ("She ___ a suggestion that we should leave earlier.", "made", ["did", "had", "got"], "make a suggestion", "đưa ra đề xuất"),
    ("We need to ___ a plan for the school trip.", "make", ["do", "have", "get"], "make a plan", "lập kế hoạch"),
    ("It does not ___ sense to travel at night.", "make", ["do", "have", "get"], "make sense", "có ý nghĩa, hợp lý"),
    ("Students must ___ their homework every day.", "do", ["make", "take", "have"], "do homework", "làm bài tập về nhà"),
    ("Scientists ___ research on climate change.", "do", ["make", "take", "have"], "do research", "nghiên cứu"),
    ("The storm ___ a lot of damage to the village.", "did", ["made", "took", "had"], "do damage", "gây thiệt hại"),
    ("Regular exercise will ___ you good.", "do", ["make", "take", "have"], "do somebody good", "có lợi cho ai"),
    ("She ___ the housework every Saturday morning.", "does", ["makes", "takes", "has"], "do the housework", "làm việc nhà"),
    ("He ___ his best in the competition.", "did", ["made", "took", "had"], "do one's best", "làm hết sức mình"),
    ("Could you ___ me a favour and open the window?", "do", ["make", "take", "have"], "do somebody a favour", "giúp ai một việc"),
    ("She ___ a photo of the sunset.", "took", ["made", "did", "had"], "take a photo", "chụp ảnh"),
    ("Let us ___ a break for ten minutes.", "take", ["make", "do", "have"], "take a break", "nghỉ giải lao"),
    ("He ___ the bus to school every day.", "takes", ["makes", "does", "has"], "take the bus", "đi xe buýt"),
    ("Students ___ an exam at the end of the term.", "take", ["make", "do", "have"], "take an exam", "dự thi, làm bài thi"),
    ("Please ___ notes during the lecture.", "take", ["make", "do", "have"], "take notes", "ghi chép"),
    ("She ___ part in the school play last year.", "took", ["made", "did", "had"], "take part in", "tham gia"),
    ("You must ___ responsibility for your actions.", "take", ["make", "do", "have"], "take responsibility", "chịu trách nhiệm"),
    ("He ___ advantage of the free course to improve his skills.", "took", ["made", "did", "had"], "take advantage of", "tận dụng cơ hội"),
    ("We must ___ action to protect the environment.", "take", ["make", "do", "have"], "take action", "hành động"),
    ("She ___ a risk and started her own business.", "took", ["made", "did", "had"], "take a risk", "mạo hiểm"),
    ("We ___ breakfast at seven every morning.", "have", ["make", "do", "take"], "have breakfast", "ăn sáng"),
    ("They ___ a long conversation about their plans.", "had", ["made", "did", "took"], "have a conversation", "trò chuyện"),
    ("She ___ difficulty understanding the new lesson.", "has", ["makes", "does", "takes"], "have difficulty", "gặp khó khăn"),
    ("We ___ a lot of fun at the beach yesterday.", "had", ["made", "did", "took"], "have fun", "vui chơi"),
    ("Let me ___ a look at your essay.", "have", ["make", "do", "take"], "have a look", "xem qua"),
    ("He ___ a rest after lunch every day.", "has", ["makes", "does", "takes"], "have a rest", "nghỉ ngơi"),
    ("Please ___ attention to the teacher's instructions.", "pay", ["make", "do", "take"], "pay attention", "chú ý"),
    ("She ___ a visit to her grandparents last weekend.", "paid", ["made", "did", "took"], "pay a visit", "đến thăm"),
    ("He ___ the bill after dinner.", "paid", ["made", "did", "took"], "pay the bill", "trả hóa đơn"),
    ("She always ___ her promises.", "keeps", ["makes", "does", "takes"], "keep a promise", "giữ lời hứa"),
    ("Please ___ this secret between us.", "keep", ["make", "do", "take"], "keep a secret", "giữ bí mật"),
    ("He ___ a record of all his expenses.", "keeps", ["makes", "does", "takes"], "keep a record", "ghi lại, lưu hồ sơ"),
    ("Try to ___ calm during the interview.", "keep", ["make", "do", "take"], "keep calm", "giữ bình tĩnh"),
    ("She ___ the world record in swimming.", "broke", ["made", "did", "took"], "break a record", "phá kỷ lục"),
    ("He ___ the law and was fined.", "broke", ["made", "did", "took"], "break the law", "vi phạm pháp luật"),
    ("She ___ a cold after walking in the rain.", "caught", ["made", "did", "took"], "catch a cold", "bị cảm lạnh"),
    ("Hurry up or we will ___ the bus.", "miss", ["make", "do", "take"], "miss the bus", "lỡ xe buýt"),
    ("Do not ___ this opportunity to study abroad.", "miss", ["make", "do", "take"], "miss an opportunity", "bỏ lỡ cơ hội"),
    ("The charity ___ money for poor children.", "raises", ["makes", "does", "takes"], "raise money", "gây quỹ"),
    ("The campaign aims to ___ awareness of pollution.", "raise", ["make", "do", "take"], "raise awareness", "nâng cao nhận thức"),
    ("They ___ an agreement after long negotiations.", "reached", ["made", "did", "took"], "reach an agreement", "đạt thỏa thuận"),
    ("She finally ___ her goal of becoming a doctor.", "reached", ["made", "did", "took"], "reach a goal", "đạt mục tiêu"),
    ("We must ___ the deadline for this project.", "meet", ["make", "do", "take"], "meet a deadline", "kịp hạn chót"),
    ("The new course ___ the needs of students.", "meets", ["makes", "does", "takes"], "meet needs", "đáp ứng nhu cầu"),
    ("He ___ a lot of experience working abroad.", "gained", ["made", "did", "took"], "gain experience", "thu được kinh nghiệm"),
    ("She ___ weight after the holidays.", "gained", ["made", "did", "took"], "gain weight", "tăng cân"),
    ("He ___ his temper when he heard the news.", "lost", ["made", "did", "took"], "lose one's temper", "mất bình tĩnh, nổi nóng"),
    ("She ___ patience with the noisy children.", "lost", ["made", "did", "took"], "lose patience", "mất kiên nhẫn"),
    ("Buying online can ___ a lot of time.", "save", ["make", "do", "take"], "save time", "tiết kiệm thời gian"),
    ("The doctor ___ the patient's life.", "saved", ["made", "did", "took"], "save a life", "cứu sống"),
    ("She ___ too much time on social media.", "spends", ["makes", "does", "takes"], "spend time", "dành/tiêu tốn thời gian"),
    ("Do not ___ money on things you do not need.", "waste", ["make", "do", "take"], "waste money", "lãng phí tiền"),
    ("She ___ a goal to read one book a month.", "set", ["made", "did", "took"], "set a goal", "đặt mục tiêu"),
    ("Parents should ___ a good example for their children.", "set", ["make", "do", "take"], "set an example", "làm gương"),
    ("The teacher ___ us permission to leave early.", "gave", ["made", "did", "took"], "give permission", "cho phép"),
    ("She ___ a presentation about climate change.", "gave", ["made", "did", "took"], "give a presentation", "thuyết trình"),
    ("He ___ great interest in science.", "shows", ["makes", "does", "takes"], "show interest", "thể hiện sự quan tâm"),
    ("Education plays an important ___ in society.", "role", ["job", "work", "task"], "play a role", "đóng vai trò"),
    ("He ___ a business selling handmade products.", "runs", ["makes", "does", "takes"], "run a business", "điều hành kinh doanh"),
    ("The committee ___ a meeting every month.", "holds", ["makes", "does", "takes"], "hold a meeting", "tổ chức cuộc họp"),
    ("The advertisement ___ attention to the new product.", "draws", ["makes", "does", "takes"], "draw attention", "thu hút sự chú ý"),
    ("We must ___ the problem of plastic waste.", "solve", ["make", "do", "take"], "solve a problem", "giải quyết vấn đề"),
    ("She ___ the phone as soon as it rang.", "answered", ["made", "did", "took"], "answer the phone", "nghe điện thoại"),
    ("He ___ a question about the homework.", "asked", ["made", "did", "took"], "ask a question", "đặt câu hỏi"),
    ("She ___ a story to her children every night.", "tells", ["makes", "does", "takes"], "tell a story", "kể chuyện"),
    ("Always ___ the truth, even when it is difficult.", "tell", ["make", "do", "take"], "tell the truth", "nói sự thật"),
    ("He ___ a lie about his age.", "told", ["made", "did", "took"], "tell a lie", "nói dối"),
    # trạng từ + tính từ / động từ (collocation nâng cao)
    ("This book is ___ recommended for beginners.", "highly", ["deeply", "bitterly", "heavily"], "highly recommended", "được đánh giá/giới thiệu rất cao"),
    ("She was ___ concerned about her son's health.", "deeply", ["fully", "bitterly", "widely"], "deeply concerned", "rất lo lắng"),
    ("I ___ agree with your opinion.", "strongly", ["highly", "widely", "bitterly"], "strongly agree", "hoàn toàn đồng ý"),
    ("He is ___ aware of the risks.", "fully", ["bitterly", "heavily", "seriously"], "fully aware", "nhận thức đầy đủ"),
    ("She was ___ disappointed with the result.", "bitterly", ["widely", "heavily", "fully"], "bitterly disappointed", "thất vọng sâu sắc"),
    ("He was ___ injured in the accident.", "seriously", ["highly", "bitterly", "widely"], "seriously injured", "bị thương nặng"),
    ("English is ___ spoken around the world.", "widely", ["deeply", "bitterly", "heavily"], "widely spoken", "được nói rộng rãi"),
    ("The two issues are ___ related.", "closely", ["bitterly", "heavily", "seriously"], "closely related", "liên quan chặt chẽ"),
    ("The river is ___ polluted by factory waste.", "heavily", ["bitterly", "widely", "fully"], "heavily polluted", "ô nhiễm nặng"),
    ("The building was ___ damaged by the fire.", "badly", ["highly", "bitterly", "widely"], "badly damaged", "hư hại nặng"),
    ("She is a ___ known singer in her country.", "well", ["highly", "deeply", "bitterly"], "well known", "nổi tiếng, được biết đến nhiều"),
    ("It is ___ clear that he is telling the truth.", "perfectly", ["bitterly", "heavily", "widely"], "perfectly clear", "rõ ràng hoàn toàn"),
    ("Their opinions are ___ different.", "totally", ["bitterly", "heavily", "widely"], "totally different", "hoàn toàn khác nhau"),
    ("I am ___ sure that I locked the door.", "absolutely", ["bitterly", "heavily", "widely"], "absolutely sure", "chắc chắn tuyệt đối"),
    ("Learning a language is ___ important nowadays.", "extremely", ["bitterly", "heavily", "widely"], "extremely important", "cực kỳ quan trọng"),
    ("The city is becoming ___ popular with tourists.", "increasingly", ["bitterly", "heavily", "deeply"], "increasingly popular", "ngày càng phổ biến"),
    ("Prices have risen ___ in recent years.", "significantly", ["bitterly", "widely", "deeply"], "rise significantly", "tăng đáng kể"),
    ("She ___ forgot about the meeting.", "completely", ["bitterly", "heavily", "widely"], "completely forget", "quên hoàn toàn"),
    ("We ___ enjoyed our holiday in the mountains.", "thoroughly", ["bitterly", "heavily", "widely"], "thoroughly enjoy", "tận hưởng trọn vẹn"),
    ("Please ___ consider all the options before deciding.", "carefully", ["bitterly", "heavily", "highly"], "carefully consider", "cân nhắc kỹ lưỡng"),
]


def collocation_pool():
    G = []
    for prompt, correct, dists, phrase, meaning in PHRASAL + COLLOCATIONS:
        G.append(mcq(
            prompt, correct, dists,
            f"Cụm đúng là '{phrase}' nghĩa là {meaning}. Trong ngữ cảnh của câu, chỉ '{correct}' kết hợp tự nhiên và đúng nghĩa với phần còn lại; "
            "các lựa chọn khác hoặc tạo cụm không tồn tại hoặc làm câu sai nghĩa. Đây là dạng collocation/phrasal verb thường xuất hiện trong đề chuyên.",
            "Collocation / Phrasal verb"))
    return G


# =============================================================== WORD FORM
# (từ gốc, đáp án, câu có chỗ trống, loại từ + nghĩa tiếng Việt)

WORD_FORMS = [
    ("CARE", "careful", "She is very ___ with her money and never wastes it.", "tính từ: cẩn thận"),
    ("CARE", "careless", "His ___ driving nearly caused an accident.", "tính từ: bất cẩn, cẩu thả"),
    ("CARE", "carefully", "Please listen ___ to the instructions.", "trạng từ: một cách cẩn thận"),
    ("HAPPY", "happiness", "Money cannot buy true ___.", "danh từ: hạnh phúc (happy -> happiness, y đổi thành i)"),
    ("HAPPY", "unhappy", "She felt ___ about leaving her hometown.", "tính từ phủ định: không vui, buồn"),
    ("HAPPY", "happily", "The children played ___ in the garden.", "trạng từ: một cách vui vẻ"),
    ("DECIDE", "decision", "Making a ___ about your future is never easy.", "danh từ: quyết định"),
    ("DECIDE", "decisive", "A leader must be ___ in difficult situations.", "tính từ: quyết đoán"),
    ("CREATE", "creative", "She has a ___ mind and loves designing new things.", "tính từ: sáng tạo"),
    ("CREATE", "creation", "The ___ of the new park took two years.", "danh từ: sự tạo ra, sáng tạo"),
    ("CREATE", "creator", "He is the ___ of this popular website.", "danh từ chỉ người: người sáng tạo"),
    ("EDUCATE", "education", "___ plays an important role in reducing poverty.", "danh từ: giáo dục"),
    ("EDUCATE", "educational", "The trip was both fun and ___.", "tính từ: mang tính giáo dục"),
    ("INVENT", "invention", "The telephone was a great ___ of the 19th century.", "danh từ: phát minh"),
    ("INVENT", "inventor", "Alexander Graham Bell was a famous ___.", "danh từ chỉ người: nhà phát minh"),
    ("COMPETE", "competition", "She won first prize in the singing ___.", "danh từ: cuộc thi, sự cạnh tranh"),
    ("COMPETE", "competitive", "The job market is becoming more ___.", "tính từ: cạnh tranh, có tính thi đua"),
    ("COMPETE", "competitor", "Each ___ must register before the race.", "danh từ chỉ người: đối thủ, thí sinh dự thi"),
    ("POLLUTE", "pollution", "Air ___ is a serious problem in big cities.", "danh từ: ô nhiễm"),
    ("POLLUTE", "polluted", "The river is too ___ for fish to live in.", "tính từ: bị ô nhiễm"),
    ("DEVELOP", "development", "The ___ of technology has changed our lives.", "danh từ: sự phát triển"),
    ("DEVELOP", "developing", "Vietnam is a ___ country with a young population.", "tính từ: đang phát triển"),
    ("IMPROVE", "improvement", "There has been a great ___ in her English.", "danh từ: sự cải thiện, tiến bộ"),
    ("ACHIEVE", "achievement", "Winning the scholarship was a great ___.", "danh từ: thành tựu"),
    ("DIFFER", "difference", "There is a big ___ between the two cultures.", "danh từ: sự khác biệt"),
    ("DIFFER", "different", "Their opinions are completely ___.", "tính từ: khác nhau"),
    ("DIFFER", "differently", "People learn ___; some prefer reading, others listening.", "trạng từ: một cách khác nhau"),
    ("IMPORTANT", "importance", "He stressed the ___ of regular exercise.", "danh từ: tầm quan trọng"),
    ("IMPORTANT", "unimportant", "Do not waste time on ___ details.", "tính từ phủ định: không quan trọng"),
    ("POSSIBLE", "possibility", "There is a ___ that the train will be late.", "danh từ: khả năng có thể xảy ra"),
    ("POSSIBLE", "impossible", "It is ___ to finish this work in one hour.", "tính từ phủ định: không thể"),
    ("POSSIBLE", "possibly", "She will ___ join us if she finishes work early.", "trạng từ: có thể, có lẽ"),
    ("SUCCESS", "successful", "She is a ___ businesswoman.", "tính từ: thành công (success + ful, một chữ l ở cuối)"),
    ("SUCCESS", "successfully", "He ___ completed the course last month.", "trạng từ: một cách thành công"),
    ("SUCCESS", "succeed", "If you work hard, you will ___ in life.", "động từ: thành công"),
    ("BEAUTY", "beautiful", "She wore a ___ dress to the party.", "tính từ: đẹp (beauty -> beautiful, y đổi thành i)"),
    ("BEAUTY", "beautifully", "She sings ___ in the school choir.", "trạng từ: một cách hay/đẹp"),
    ("DANGER", "dangerous", "It is ___ to swim in this river.", "tính từ: nguy hiểm"),
    ("DANGER", "dangerously", "He was driving ___ fast on the wet road.", "trạng từ: một cách nguy hiểm"),
    ("COMFORT", "comfortable", "This chair is very ___ to sit on.", "tính từ: thoải mái, dễ chịu"),
    ("COMFORT", "uncomfortable", "These shoes are ___; they hurt my feet.", "tính từ phủ định: không thoải mái"),
    ("INTEREST", "interesting", "This is an ___ book about space travel.", "tính từ chỉ vật: thú vị"),
    ("INTEREST", "interested", "She is ___ in learning Japanese.", "tính từ chỉ cảm xúc người: quan tâm, thích thú"),
    ("EXCITE", "exciting", "The football match was very ___.", "tính từ chỉ vật/sự việc: hấp dẫn, gây hứng thú"),
    ("EXCITE", "excited", "The children were ___ about the school trip.", "tính từ chỉ cảm xúc người: hào hứng"),
    ("EXCITE", "excitement", "There was great ___ before the final match.", "danh từ: sự hào hứng, phấn khích"),
    ("SURPRISE", "surprising", "It is ___ that he passed the exam without studying.", "tính từ chỉ sự việc: đáng ngạc nhiên"),
    ("SURPRISE", "surprised", "She was ___ to hear the good news.", "tính từ chỉ cảm xúc người: ngạc nhiên"),
    ("BORE", "boring", "The lecture was so ___ that some students fell asleep.", "tính từ chỉ sự việc: nhàm chán"),
    ("BORE", "bored", "I feel ___ when there is nothing to do.", "tính từ chỉ cảm xúc người: chán"),
    ("TIRE", "tiring", "It was a ___ journey of ten hours.", "tính từ chỉ sự việc: gây mệt"),
    ("TIRE", "tired", "She felt ___ after working all day.", "tính từ chỉ cảm xúc người: mệt"),
    ("AMAZE", "amazing", "The view from the mountain was ___.", "tính từ chỉ sự việc: tuyệt vời, đáng kinh ngạc"),
    ("AMAZE", "amazed", "We were ___ by her singing talent.", "tính từ chỉ cảm xúc người: kinh ngạc"),
    ("CONFUSE", "confusing", "The instructions are ___; I do not understand them.", "tính từ chỉ sự việc: gây khó hiểu"),
    ("CONFUSE", "confused", "She looked ___ when I asked her the question.", "tính từ chỉ cảm xúc người: bối rối"),
    ("CONFUSE", "confusion", "There was some ___ about the meeting time.", "danh từ: sự nhầm lẫn, bối rối"),
    ("SATISFY", "satisfaction", "He felt great ___ after finishing the project.", "danh từ: sự hài lòng"),
    ("SATISFY", "satisfied", "She was ___ with her exam results.", "tính từ: hài lòng"),
    ("DEPEND", "dependent", "Children are ___ on their parents.", "tính từ: phụ thuộc"),
    ("DEPEND", "independent", "She became ___ after getting a job.", "tính từ phủ định: độc lập, tự lập"),
    ("DEPEND", "independence", "The country gained ___ in 1945.", "danh từ: độc lập"),
    ("RELY", "reliable", "He is a ___ friend; you can trust him.", "tính từ: đáng tin cậy"),
    ("RELY", "unreliable", "The old car is ___ and often breaks down.", "tính từ phủ định: không đáng tin cậy"),
    ("SCIENCE", "scientific", "This is a ___ explanation of the phenomenon.", "tính từ: khoa học"),
    ("SCIENCE", "scientist", "She wants to become a ___ in the future.", "danh từ chỉ người: nhà khoa học"),
    ("MUSIC", "musical", "He has great ___ talent.", "tính từ: thuộc âm nhạc, có năng khiếu nhạc"),
    ("MUSIC", "musician", "The ___ played the piano beautifully.", "danh từ chỉ người: nhạc sĩ, nhạc công"),
    ("ART", "artistic", "She has an ___ eye for colour and design.", "tính từ: có tính nghệ thuật"),
    ("ART", "artist", "The ___ painted a picture of the village.", "danh từ chỉ người: nghệ sĩ, họa sĩ"),
    ("NATURE", "natural", "We should protect ___ resources such as forests and water.", "tính từ: tự nhiên, thiên nhiên"),
    ("NATURE", "naturally", "He is ___ good at mathematics.", "trạng từ: một cách tự nhiên, bẩm sinh"),
    ("TRADITION", "traditional", "She wore a ___ dress at the festival.", "tính từ: truyền thống"),
    ("TRADITION", "traditionally", "Tet is ___ a time for family reunion.", "trạng từ: theo truyền thống"),
    ("CULTURE", "cultural", "The festival is an important ___ event.", "tính từ: thuộc văn hóa"),
    ("ECONOMY", "economic", "The country faces serious ___ problems.", "tính từ: thuộc kinh tế"),
    ("ECONOMY", "economist", "The ___ predicted slower growth this year.", "danh từ chỉ người: nhà kinh tế học"),
    ("POLITICS", "political", "He is interested in ___ issues.", "tính từ: thuộc chính trị"),
    ("POLITICS", "politician", "The ___ promised to improve education.", "danh từ chỉ người: chính trị gia"),
    ("ENVIRONMENT", "environmental", "___ protection is everyone's responsibility.", "tính từ: thuộc môi trường"),
    ("ENVIRONMENT", "environmentalist", "The ___ campaigned to save the forest.", "danh từ chỉ người: nhà bảo vệ môi trường"),
    ("HEALTH", "healthy", "Eating vegetables keeps you ___.", "tính từ: khỏe mạnh, lành mạnh"),
    ("HEALTH", "unhealthy", "Smoking is an ___ habit.", "tính từ phủ định: không lành mạnh"),
    ("WEALTH", "wealthy", "He became ___ after starting his own company.", "tính từ: giàu có"),
    ("STRENGTH", "strong", "She is ___ enough to lift the heavy box.", "tính từ: khỏe, mạnh"),
    ("STRENGTH", "strengthen", "Exercise helps ___ your muscles.", "động từ: làm mạnh thêm, tăng cường"),
    ("LENGTH", "lengthen", "The days ___ in summer.", "động từ: dài ra, kéo dài"),
    ("WIDTH", "widen", "They plan to ___ the road next year.", "động từ: mở rộng (bề ngang)"),
    ("DEPTH", "deepen", "Reading can ___ your understanding of the world.", "động từ: làm sâu sắc thêm"),
    ("BRAVE", "bravery", "The soldier was praised for his ___.", "danh từ: lòng dũng cảm"),
    ("BRAVE", "bravely", "She ___ faced her fears.", "trạng từ: một cách dũng cảm"),
    ("KIND", "kindness", "Thank you for your ___ and help.", "danh từ: lòng tốt"),
    ("KIND", "kindly", "She ___ offered to help me with my luggage.", "trạng từ: một cách tử tế"),
    ("HONEST", "honesty", "___ is the best policy.", "danh từ: tính trung thực"),
    ("HONEST", "dishonest", "It is ___ to copy other people's work.", "tính từ phủ định: không trung thực"),
    ("POLITE", "politeness", "___ is important in communication.", "danh từ: sự lịch sự"),
    ("POLITE", "impolite", "It is ___ to interrupt others while they are speaking.", "tính từ phủ định: bất lịch sự"),
    ("PATIENT", "patience", "Teaching young children requires great ___.", "danh từ: sự kiên nhẫn"),
    ("PATIENT", "impatient", "He became ___ while waiting in the long queue.", "tính từ phủ định: thiếu kiên nhẫn"),
    ("CONFIDENT", "confidence", "Speaking in public builds your ___.", "danh từ: sự tự tin"),
    ("CONFIDENT", "confidently", "She answered the questions ___.", "trạng từ: một cách tự tin"),
    ("CURIOUS", "curiosity", "Children learn through natural ___.", "danh từ: sự tò mò, ham hiểu biết"),
    ("GENEROUS", "generosity", "We were touched by his ___.", "danh từ: lòng hào phóng"),
    ("FAMOUS", "fame", "She achieved ___ as a singer at a young age.", "danh từ: danh tiếng"),
    ("POPULAR", "popularity", "The singer's ___ grew after her first album.", "danh từ: sự nổi tiếng, được yêu thích"),
    ("POPULAR", "unpopular", "The new rule proved ___ with students.", "tính từ phủ định: không được ưa thích"),
    ("NECESSARY", "necessity", "Clean water is a basic ___ of life.", "danh từ: sự cần thiết, nhu cầu thiết yếu"),
    ("NECESSARY", "unnecessary", "Avoid ___ risks when driving.", "tính từ phủ định: không cần thiết"),
    ("REGULAR", "regularly", "She exercises ___ to stay fit.", "trạng từ: thường xuyên, đều đặn"),
    ("REGULAR", "irregular", "His heartbeat was ___ and worried the doctor.", "tính từ phủ định: không đều, bất thường"),
    ("RESPONSIBLE", "responsibility", "Taking ___ for your actions shows maturity.", "danh từ: trách nhiệm"),
    ("RESPONSIBLE", "irresponsible", "It was ___ of him to leave the children alone.", "tính từ phủ định: vô trách nhiệm"),
    ("AVAILABLE", "availability", "Please check the ___ of tickets online.", "danh từ: sự có sẵn"),
    ("AVAILABLE", "unavailable", "The manager is ___ at the moment; please call later.", "tính từ phủ định: không có mặt/không sẵn có"),
    ("ACTIVE", "activity", "Outdoor ___ is good for children's health.", "danh từ: hoạt động"),
    ("ACTIVE", "actively", "Students should ___ participate in class discussions.", "trạng từ: một cách tích cực/chủ động"),
    ("EFFECTIVE", "effectively", "She communicates ___ with people from different cultures.", "trạng từ: một cách hiệu quả"),
    ("EFFECTIVE", "ineffective", "The old method proved ___ and was abandoned.", "tính từ phủ định: không hiệu quả"),
    ("ATTRACT", "attraction", "The old town is a popular tourist ___.", "danh từ: điểm thu hút, sự hấp dẫn"),
    ("ATTRACT", "attractive", "She wore an ___ dress to the party.", "tính từ: hấp dẫn, cuốn hút"),
    ("PROTECT", "protection", "Sunscreen provides ___ against the sun.", "danh từ: sự bảo vệ"),
    ("PROTECT", "protective", "Parents are naturally ___ of their children.", "tính từ: có tính bảo vệ, che chở"),
    ("PREVENT", "prevention", "___ is better than cure.", "danh từ: sự phòng ngừa"),
    ("INFORM", "information", "Please give me some ___ about the course.", "danh từ không đếm được: thông tin"),
    ("INFORM", "informative", "The talk was very ___ and useful.", "tính từ: giàu thông tin, bổ ích"),
    ("COMMUNICATE", "communication", "Good ___ is essential in teamwork.", "danh từ: giao tiếp, truyền thông"),
    ("CELEBRATE", "celebration", "The ___ lasted all night.", "danh từ: lễ kỷ niệm, sự ăn mừng"),
    ("INVITE", "invitation", "Thank you for your ___ to the party.", "danh từ: lời mời, thiệp mời"),
    ("PREPARE", "preparation", "Careful ___ is the key to success in exams.", "danh từ: sự chuẩn bị"),
    ("DESCRIBE", "description", "Give a ___ of your hometown.", "danh từ: bài miêu tả, sự mô tả"),
    ("EXPLAIN", "explanation", "His ___ was clear and easy to understand.", "danh từ: lời giải thích"),
    ("DISCUSS", "discussion", "We had a long ___ about the plan.", "danh từ: cuộc thảo luận"),
    ("INTRODUCE", "introduction", "The ___ of the book explains its purpose.", "danh từ: phần giới thiệu, lời mở đầu"),
    ("PRODUCE", "production", "The ___ of rice has increased this year.", "danh từ: sản xuất, sản lượng"),
    ("PRODUCE", "product", "This ___ is made from recycled materials.", "danh từ: sản phẩm"),
    ("PRODUCE", "producer", "Vietnam is a major ___ of coffee.", "danh từ chỉ người/nước: nhà sản xuất"),
    ("REDUCE", "reduction", "There has been a ___ in air pollution.", "danh từ: sự giảm bớt"),
    ("EMPLOY", "employment", "The new factory will create ___ for local people.", "danh từ: việc làm"),
    ("EMPLOY", "employer", "Her ___ gave her a promotion.", "danh từ chỉ người: người sử dụng lao động, chủ"),
    ("EMPLOY", "employee", "Each ___ must wear an identity badge.", "danh từ chỉ người: nhân viên"),
    ("EMPLOY", "unemployed", "He has been ___ since the factory closed.", "tính từ: thất nghiệp"),
    ("EMPLOY", "unemployment", "___ is a serious social problem.", "danh từ: tình trạng thất nghiệp"),
    ("GOVERN", "government", "The ___ has invested in rural education.", "danh từ: chính phủ"),
    ("MANAGE", "management", "Good time ___ helps students study effectively.", "danh từ: sự quản lý"),
    ("MANAGE", "manager", "The ___ approved our plan.", "danh từ chỉ người: người quản lý"),
    ("LEAD", "leadership", "She showed strong ___ during the crisis.", "danh từ: khả năng lãnh đạo"),
    ("LEAD", "leader", "He is a natural ___ whom everyone trusts.", "danh từ chỉ người: nhà lãnh đạo, thủ lĩnh"),
    ("TEACH", "teacher", "My English ___ is very patient.", "danh từ chỉ người: giáo viên"),
    ("LEARN", "learner", "A good ___ asks questions and practises regularly.", "danh từ chỉ người: người học"),
    ("WRITE", "writer", "She is a famous ___ of children's books.", "danh từ chỉ người: nhà văn, người viết"),
    ("SING", "singer", "The ___ performed in front of thousands of fans.", "danh từ chỉ người: ca sĩ"),
    ("ACT", "action", "We must take ___ to protect the environment.", "danh từ: hành động"),
    ("ACT", "actor", "The ___ won an award for his performance.", "danh từ chỉ người: diễn viên"),
    ("DIRECT", "directions", "Can you give me ___ to the station?", "danh từ số nhiều: chỉ dẫn đường đi"),
    ("DIRECT", "director", "The ___ of the film is only thirty years old.", "danh từ chỉ người: đạo diễn, giám đốc"),
    ("DIRECT", "directly", "She spoke ___ to the manager about the problem.", "trạng từ: trực tiếp, thẳng thắn"),
    ("DIRECT", "indirect", "Smoking has ___ effects on children's health.", "tính từ phủ định: gián tiếp"),
    ("CONSTRUCT", "construction", "The ___ of the bridge took three years.", "danh từ: việc xây dựng, công trình"),
    ("DESTROY", "destruction", "The storm caused great ___ in the village.", "danh từ: sự phá hủy"),
    ("DESTROY", "destructive", "War has ___ effects on society.", "tính từ: có tính phá hoại"),
    ("CONSIDER", "consideration", "After careful ___, we accepted the offer.", "danh từ: sự cân nhắc"),
    ("CONSIDER", "considerate", "It was ___ of you to help the old lady.", "tính từ: chu đáo, biết nghĩ cho người khác"),
    ("EXPECT", "expectations", "The results exceeded our ___.", "danh từ số nhiều: những kỳ vọng"),
    ("EXPECT", "unexpected", "His arrival was completely ___.", "tính từ phủ định: bất ngờ, không lường trước"),
    ("EXPECT", "unexpectedly", "She ___ won the competition.", "trạng từ: một cách bất ngờ"),
    ("IMAGINE", "imagination", "Children have a rich ___.", "danh từ: trí tưởng tượng"),
    ("IMAGINE", "imaginative", "She wrote an ___ story about a flying house.", "tính từ: giàu tưởng tượng, sáng tạo"),
    ("IMAGINE", "imaginary", "The child has an ___ friend.", "tính từ: tưởng tượng, không có thật"),
    ("RECOGNIZE", "recognition", "She received ___ for her hard work.", "danh từ: sự công nhận, ghi nhận"),
    ("ORGANIZE", "organization", "He works for an international ___.", "danh từ: tổ chức"),
    ("ORGANIZE", "organized", "She is very ___ and never misses deadlines.", "tính từ: có tổ chức, ngăn nắp"),
    ("ARGUE", "argument", "They had an ___ about money.", "danh từ: cuộc tranh cãi, lập luận"),
    ("AGREE", "agreement", "The two sides reached an ___.", "danh từ: thỏa thuận, sự đồng ý"),
    ("AGREE", "disagree", "I ___ with your opinion on this issue.", "động từ phủ định: không đồng ý"),
    ("AGREE", "disagreement", "There was ___ among the members about the plan.", "danh từ: sự bất đồng"),
    ("APPEAR", "appearance", "Her sudden ___ surprised everyone.", "danh từ: sự xuất hiện; vẻ ngoài"),
    ("APPEAR", "disappear", "The magician made the coin ___ before our eyes.", "động từ phủ định: biến mất"),
    ("ARRIVE", "arrival", "We waited for the ___ of the train.", "danh từ: sự đến nơi"),
    ("DEPART", "departure", "The ___ of the flight was delayed by fog.", "danh từ: sự khởi hành"),
    ("DIE", "death", "His ___ shocked the whole village.", "danh từ: cái chết"),
    ("DIE", "dead", "The flowers are ___ because nobody watered them.", "tính từ: chết, héo chết"),
    ("LIVE", "life", "___ in the countryside is peaceful.", "danh từ: cuộc sống"),
    ("LIVE", "alive", "The fish is still ___ in the tank.", "tính từ: còn sống"),
    ("LIVE", "lively", "She is a ___ girl who loves dancing.", "tính từ: sôi nổi, hoạt bát"),
    ("FREE", "freedom", "Everyone deserves ___ of speech.", "danh từ: tự do"),
    ("FREE", "freely", "Birds can fly ___ in the sky.", "trạng từ: một cách tự do"),
    ("WISE", "wisdom", "With age comes ___.", "danh từ: sự khôn ngoan, trí tuệ"),
    ("WISE", "wisely", "She ___ chose to save money for the future.", "trạng từ: một cách khôn ngoan"),
    ("PROUD", "pride", "He takes great ___ in his work.", "danh từ: niềm tự hào"),
    ("PROUD", "proudly", "She ___ showed her certificate to her parents.", "trạng từ: một cách tự hào"),
    ("ANGRY", "anger", "He could not hide his ___ at the unfair decision.", "danh từ: sự tức giận"),
    ("ANGRY", "angrily", "She ___ slammed the door.", "trạng từ: một cách tức giận"),
    ("HUNGRY", "hunger", "___ is still a problem in some parts of the world.", "danh từ: nạn đói, cơn đói"),
    ("SLEEP", "sleepy", "I feel ___ after lunch.", "tính từ: buồn ngủ"),
    ("SLEEP", "asleep", "The baby is fast ___ in her mother's arms.", "tính từ: đang ngủ"),
    ("SLEEP", "sleepless", "He spent a ___ night worrying about the exam.", "tính từ: không ngủ được, mất ngủ"),
    ("LUCK", "lucky", "She was ___ to catch the last bus.", "tính từ: may mắn"),
    ("LUCK", "luckily", "___ , nobody was hurt in the accident.", "trạng từ: may mắn thay"),
    ("LUCK", "unlucky", "He was ___ to miss the train by one minute.", "tính từ phủ định: không may mắn"),
    ("RAIN", "rainy", "It was a ___ day, so we stayed indoors.", "tính từ: mưa, có mưa"),
    ("SUN", "sunny", "We had a ___ day at the beach.", "tính từ: nắng, có nắng"),
    ("CLOUD", "cloudy", "The sky is ___; it may rain later.", "tính từ: nhiều mây"),
    ("WIND", "windy", "It is too ___ to fly a kite safely near the road.", "tính từ: có gió, lộng gió"),
    ("FRIEND", "friendship", "Their ___ has lasted for twenty years.", "danh từ: tình bạn"),
    ("FRIEND", "friendly", "The people in this village are very ___.", "tính từ: thân thiện"),
    ("FRIEND", "unfriendly", "His ___ attitude made others uncomfortable.", "tính từ phủ định: không thân thiện"),
    ("CHILD", "childhood", "She spent her ___ in a small village.", "danh từ: thời thơ ấu"),
    ("NEIGHBOR", "neighborhood", "Our ___ is quiet and safe.", "danh từ: khu phố, vùng lân cận"),
    ("MEMBER", "membership", "___ of the club costs very little.", "danh từ: tư cách thành viên, hội viên"),
    ("RELATION", "relationship", "She has a good ___ with her teachers.", "danh từ: mối quan hệ"),
    ("PARTNER", "partnership", "Their business ___ lasted ten years.", "danh từ: quan hệ đối tác, sự hợp tác"),
    ("SCHOLAR", "scholarship", "She won a ___ to study abroad.", "danh từ: học bổng"),
    ("CHAMPION", "championship", "He won the national ___ last year.", "danh từ: chức vô địch, giải vô địch"),
    ("TOUR", "tourism", "___ brings income to many coastal towns.", "danh từ: du lịch (ngành)"),
    ("TOUR", "tourists", "Many ___ visit Ha Long Bay every year.", "danh từ chỉ người số nhiều: khách du lịch"),
    ("JOURNAL", "journalist", "The ___ interviewed the famous singer.", "danh từ chỉ người: nhà báo"),
    ("TECHNOLOGY", "technological", "___ advances have changed education.", "tính từ: thuộc công nghệ"),
    ("USE", "useful", "This dictionary is very ___ for learners.", "tính từ: hữu ích"),
    ("USE", "useless", "This old phone is ___; it cannot be repaired.", "tính từ phủ định: vô dụng"),
    ("USE", "user", "Each ___ needs a password to log in.", "danh từ chỉ người: người dùng"),
    ("HELP", "helpful", "She is always ___ to her classmates.", "tính từ: hay giúp đỡ, hữu ích"),
    ("HELP", "helpless", "The baby bird looked ___ on the ground.", "tính từ: bất lực, không tự giúp được"),
    ("HOPE", "hopeful", "We are ___ that the weather will improve.", "tính từ: hy vọng, đầy hy vọng"),
    ("HOPE", "hopeless", "The situation seemed ___ at first.", "tính từ phủ định: vô vọng"),
    ("HOPE", "hopefully", "___, we will arrive before dark.", "trạng từ: hy vọng rằng"),
    ("POWER", "powerful", "The new engine is very ___.", "tính từ: mạnh mẽ, có sức mạnh"),
    ("POWER", "powerless", "He felt ___ to change the decision.", "tính từ: bất lực, không có quyền lực"),
    ("WONDER", "wonderful", "We had a ___ time at the festival.", "tính từ: tuyệt vời"),
    ("WONDER", "wonderfully", "She sang ___ at the concert.", "trạng từ: một cách tuyệt vời"),
    ("THANK", "thankful", "We are ___ for your support.", "tính từ: biết ơn"),
    ("THANK", "thankfully", "___, the rain stopped before the match.", "trạng từ: may mắn thay, đáng mừng là"),
    ("PEACE", "peaceful", "The village is ___ and quiet.", "tính từ: yên bình"),
    ("PEACE", "peacefully", "The baby slept ___ in her cot.", "trạng từ: một cách yên bình"),
    ("THOUGHT", "thoughtful", "It was ___ of you to bring flowers.", "tính từ: chu đáo, sâu sắc"),
    ("THOUGHT", "thoughtless", "His ___ remark hurt her feelings.", "tính từ phủ định: thiếu suy nghĩ, vô tâm"),
    ("PAIN", "painful", "The injury was very ___.", "tính từ: đau đớn"),
    ("PAIN", "painless", "The treatment was quick and ___.", "tính từ: không đau"),
    ("HARM", "harmful", "Smoking is ___ to your health.", "tính từ: có hại"),
    ("HARM", "harmless", "This spider is ___ to humans.", "tính từ: vô hại"),
    ("SKILL", "skilful", "She is a ___ pianist.", "tính từ: khéo léo, điêu luyện"),
    ("SKILL", "skilled", "The factory needs ___ workers.", "tính từ: có tay nghề, lành nghề"),
    ("TALENT", "talented", "He is a ___ young musician.", "tính từ: tài năng"),
    ("ENERGY", "energetic", "Children are usually very ___.", "tính từ: tràn đầy năng lượng"),
    ("LOGIC", "logical", "His argument was clear and ___.", "tính từ: hợp logic, hợp lý"),
    ("LOGIC", "illogical", "It is ___ to expect results without effort.", "tính từ phủ định: phi logic"),
    ("LEGAL", "illegal", "It is ___ to drive without a licence.", "tính từ phủ định: bất hợp pháp"),
    ("LEGAL", "legally", "He is ___ responsible for the debt.", "trạng từ: về mặt pháp lý"),
    ("FORMAL", "informal", "We had an ___ meeting over coffee.", "tính từ phủ định: thân mật, không trang trọng"),
    ("FORMAL", "formally", "She was ___ invited to the ceremony.", "trạng từ: một cách trang trọng/chính thức"),
    ("NORMAL", "abnormal", "The test showed ___ results.", "tính từ phủ định: bất thường"),
    ("NORMAL", "normally", "We ___ start school at seven.", "trạng từ: thường, thông thường"),
    ("CORRECT", "incorrect", "His answer was ___; please try again.", "tính từ phủ định: không đúng"),
    ("CORRECT", "correctly", "She answered all the questions ___.", "trạng từ: một cách đúng đắn"),
    ("COMPLETE", "incomplete", "Your application is ___; please add your address.", "tính từ phủ định: chưa đầy đủ, chưa hoàn thành"),
    ("COMPLETE", "completely", "I ___ agree with you.", "trạng từ: hoàn toàn"),
    ("VISIBLE", "invisible", "Air is ___ but essential for life.", "tính từ phủ định: không nhìn thấy được"),
    ("SENSITIVE", "sensitivity", "She showed great ___ to other people's feelings.", "danh từ: sự nhạy cảm, tinh tế"),
    ("FLEXIBLE", "flexibility", "Online learning offers great ___ in time.", "danh từ: tính linh hoạt"),
    ("ACCESS", "accessible", "The museum is ___ to wheelchair users.", "tính từ: có thể tiếp cận được"),
    ("ACCEPT", "acceptable", "His behaviour was not ___ in class.", "tính từ: có thể chấp nhận được"),
    ("ACCEPT", "unacceptable", "Such rude behaviour is ___ at school.", "tính từ phủ định: không thể chấp nhận"),
    ("REASON", "reasonable", "The price of the hotel was quite ___.", "tính từ: hợp lý, phải chăng"),
    ("REASON", "unreasonable", "His demands were ___ and unfair.", "tính từ phủ định: vô lý, quá đáng"),
    ("VALUE", "valuable", "This experience was very ___ for her career.", "tính từ: có giá trị, quý giá"),
    ("MEMORY", "memorable", "It was a ___ trip that we will never forget.", "tính từ: đáng nhớ"),
    ("ENJOY", "enjoyable", "We had an ___ evening with friends.", "tính từ: thú vị, dễ chịu"),
    ("ENJOY", "enjoyment", "Reading gives her great ___.", "danh từ: sự thích thú, niềm vui"),
]


def word_form_pool():
    G = []
    for base, answer, sentence, note in WORD_FORMS:
        G.append({
            "prompt": f"Điền dạng đúng của từ trong ngoặc vào chỗ trống: {sentence} ({base})",
            "answer": answer,
            "explanation": (f"Từ gốc '{base}' cần đổi thành {note}: '{answer}'. "
                            "Hãy nhìn vị trí chỗ trống trong câu (sau tính từ/mạo từ cần danh từ, trước danh từ cần tính từ, "
                            "bổ nghĩa cho động từ cần trạng từ, ngữ cảnh phủ định cần tiền tố un-/in-/im-/dis-) và chú ý biến đổi chính tả khi thêm hậu tố."),
            "title": "Word form",
        })
    return G


# ================================================================ ĐỌC HIỂU
# (chủ đề, nơi chốn, chủ thể, đại từ, tính từ sở hữu, thách thức,
#  hành động, kết quả, bài học, từ vựng trong bài, nghĩa tiếng Việt)
# Đoạn văn gốc được dựng từ các tình huống này theo 6 khuôn văn phong khác nhau.

READING_TOPICS = [
    ("Thư viện cộng đồng", "a small coastal town", "local students", "they", "their",
     "the old library had very few new books", "organised a book exchange and raised money for new shelves",
     "more children began reading after school", "small shared efforts can revive a public space", "revive", "làm sống lại, khôi phục"),
    ("Trồng cây đô thị", "a busy city district", "young volunteers", "they", "their",
     "the streets had almost no shade in summer", "planted native trees along the pavements and watered them every week",
     "the streets became cooler and birds returned to the area", "green spaces improve both health and community life", "native", "bản địa, gốc địa phương"),
    ("Nước sạch cho làng", "a mountain village", "village women", "they", "their",
     "families had to walk two hours to fetch clean water", "built a rainwater tank and simple filters with help from engineers",
     "children had more time for school and illness decreased", "practical solutions can transform daily life", "transform", "thay đổi hoàn toàn"),
    ("Câu lạc bộ lập trình", "a rural secondary school", "a group of grade-nine students", "they", "their",
     "the school had only three old computers", "repaired donated machines and taught younger pupils basic coding",
     "the club won a provincial technology prize", "creativity matters more than expensive equipment", "donated", "được quyên tặng"),
    ("Bảo vệ rùa biển", "an island fishing village", "local fishermen", "they", "their",
     "sea turtles were losing their nesting beaches to rubbish", "cleaned the beach every week and guarded turtle nests at night",
     "hundreds of baby turtles reached the sea safely", "people who depend on nature can also protect it", "guarded", "canh giữ, bảo vệ"),
    ("Vườn rau cộng đồng", "a crowded neighbourhood", "retired residents", "they", "their",
     "an empty plot of land had become a dumping ground", "turned the plot into a vegetable garden shared by forty families",
     "families ate fresher food and neighbours became closer", "shared work can turn waste land into a treasure", "plot", "mảnh đất"),
    ("Sách chữ nổi", "a provincial town", "two young teachers", "they", "their",
     "blind students had almost no books they could read", "learned Braille and produced simple story books by hand",
     "blind children joined reading lessons with their classmates", "inclusion begins with removing small barriers", "barriers", "rào cản"),
    ("An toàn giao thông", "a town near a national highway", "traffic police and students", "they", "their",
     "many children crossed the road at dangerous places", "painted bright crossings and taught road safety in every class",
     "accidents near schools fell sharply within a year", "education and design together save lives", "sharply", "một cách rõ rệt, mạnh"),
    ("Điện mặt trời", "a remote hamlet", "young engineers", "they", "their",
     "the hamlet had no electricity after dark", "installed solar panels on the roofs of twenty houses",
     "children could study at night and clinics could store medicine safely", "clean energy can reach places the grid cannot", "remote", "xa xôi, hẻo lánh"),
    ("Nghề gốm truyền thống", "an old pottery village", "master craftsmen", "they", "their",
     "young people were leaving because pottery brought little income", "opened weekend classes and sold products through the internet",
     "orders increased and teenagers began learning the craft again", "tradition survives when it adapts to new markets", "adapts", "thích nghi"),
    ("Cứu hộ động vật", "a small city", "animal lovers", "they", "their",
     "abandoned dogs and cats wandered the streets hungry", "opened a shelter and organised adoption days every month",
     "over five hundred animals found new homes in two years", "compassion needs organisation to become effective", "compassion", "lòng trắc ẩn, thương cảm"),
    ("Học tiếng Anh qua phim", "a secondary school", "English teachers", "they", "their",
     "students could read English but were afraid to speak", "used short film scenes for role-play and discussion every Friday",
     "students spoke more confidently and their listening scores rose", "confidence grows when learning feels like play", "confidently", "một cách tự tin"),
    ("Chợ đồ cũ", "a university campus", "student volunteers", "they", "their",
     "graduating students threw away usable books and furniture", "held a second-hand market at the end of each term",
     "younger students saved money and less waste went to landfill", "reuse is both economical and ecological", "landfill", "bãi chôn lấp rác"),
    ("Đường xe đạp", "a flat coastal city", "city planners", "they", "their",
     "traffic jams and air pollution were getting worse", "built protected bicycle lanes connecting schools and markets",
     "thousands of residents switched from motorbikes to bicycles", "safe design changes travel habits", "protected", "được bảo vệ, tách riêng an toàn"),
    ("Ngôn ngữ ký hiệu", "a city hospital", "young nurses", "they", "their",
     "deaf patients struggled to explain their symptoms", "learned basic sign language and made picture cards for common needs",
     "deaf patients received faster and safer treatment", "communication is a part of medical care", "symptoms", "triệu chứng"),
    ("Rừng ngập mặn", "a coastal commune", "local farmers", "they", "their",
     "storms were eroding the coast and destroying shrimp ponds", "planted mangrove trees along the shoreline",
     "the coast became stable and fish returned to the area", "nature can be the strongest sea wall", "eroding", "làm xói mòn"),
    ("Bữa sáng cho học sinh nghèo", "a mountainous district", "teachers and parents", "they", "their",
     "many children arrived at school hungry and could not concentrate", "cooked a simple breakfast of rice and eggs every morning",
     "attendance improved and students learned better", "a full stomach helps an active mind", "concentrate", "tập trung"),
    ("Bảo tàng làng", "an ancient village", "elderly residents", "they", "their",
     "old farming tools and stories were being forgotten", "collected objects and recorded stories to create a village museum",
     "schoolchildren learned local history from their grandparents", "memory becomes heritage when it is shared", "heritage", "di sản"),
    ("Phân loại rác", "a new apartment block", "young residents", "they", "their",
     "all household waste was mixed together and sent to landfill", "placed colour-coded bins and taught neighbours how to sort waste",
     "half of the waste was recycled or composted within six months", "small daily habits create large environmental gains", "composted", "được ủ thành phân hữu cơ"),
    ("Âm nhạc dân gian", "a riverside town", "folk musicians", "they", "their",
     "traditional songs were rarely heard by young people", "performed in schools and recorded songs with modern arrangements",
     "teenagers formed their own folk music club", "old art forms can find new audiences", "arrangements", "bản phối khí"),
    ("Trạm thời tiết học đường", "a farming commune", "science students", "they", "their",
     "farmers had no local weather information", "built a small weather station and shared forecasts by loudspeaker",
     "farmers planned planting and harvesting more safely", "local data can solve local problems", "forecasts", "bản tin dự báo"),
    ("Hỗ trợ người cao tuổi dùng điện thoại", "a city ward", "high-school students", "they", "their",
     "many elderly people felt isolated because they could not use smartphones", "held free weekly classes teaching video calls and online safety",
     "grandparents talked to distant children every week", "technology connects generations when taught patiently", "isolated", "bị cô lập, cô đơn"),
    ("Cầu treo qua suối", "a remote valley", "villagers and engineers", "they", "their",
     "children crossed a dangerous stream to reach school in the rainy season", "built a strong suspension bridge from local materials",
     "school attendance became regular throughout the year", "infrastructure opens the door to education", "suspension", "treo (cầu treo)"),
    ("Nuôi ong bảo vệ rừng", "a forest-edge village", "young farmers", "they", "their",
     "illegal logging threatened the forest and local incomes were low", "kept bees and sold honey instead of cutting trees",
     "forest cover recovered and family incomes rose", "protecting nature can also pay", "logging", "khai thác gỗ"),
    ("Sân chơi an toàn", "a dense urban neighbourhood", "parents and architects", "they", "their",
     "children played in the street because there was no playground", "converted an unused yard into a safe playground with recycled materials",
     "children played outside daily and accidents decreased", "cities must make room for childhood", "converted", "chuyển đổi thành"),
    ("Đọc sách cho bệnh nhi", "a children's hospital", "university volunteers", "they", "their",
     "young patients felt bored and anxious during long treatment", "read stories and played educational games at their bedsides",
     "children smiled more and recovered with better spirits", "kindness is also a form of medicine", "anxious", "lo lắng, bất an"),
    ("Nước mưa cho trường học", "a dry coastal district", "school caretakers", "they", "their",
     "the school often ran out of water in the dry season", "installed gutters and tanks to collect rainwater from the roof",
     "the school had water for gardens and toilets all year", "every roof can become a reservoir", "reservoir", "bể chứa, hồ chứa"),
    ("Thư viện lưu động", "a province of scattered villages", "librarians", "they", "their",
     "children in remote villages had no access to books", "converted an old bus into a travelling library visiting twenty villages",
     "thousands of children borrowed books every month", "books should travel to readers, not only wait for them", "scattered", "nằm rải rác"),
    ("Giữ gìn nhà cổ", "an old trading town", "homeowners and historians", "they", "their",
     "ancient wooden houses were being demolished for concrete buildings", "documented the houses and trained carpenters in traditional repair",
     "the old street became a protected heritage area", "development need not erase the past", "demolished", "bị phá dỡ"),
    ("Câu lạc bộ thiên văn", "a small town with clear skies", "physics students", "they", "their",
     "students knew astronomy only from textbooks", "built simple telescopes and held public star-watching nights",
     "hundreds of residents learned to identify planets and constellations", "curiosity turns a night sky into a classroom", "constellations", "chòm sao"),
    ("Chống lãng phí thực phẩm", "a large school canteen", "student monitors", "they", "their",
     "huge amounts of leftover food were thrown away daily", "weighed leftovers, adjusted portions and composted scraps",
     "food waste fell by sixty percent in one term", "measuring a problem is the first step to solving it", "portions", "khẩu phần"),
    ("Học bơi cho trẻ em", "a river delta commune", "swimming coaches", "they", "their",
     "drowning accidents among children were tragically common", "taught free swimming lessons in a safe enclosed pond area",
     "every child in the commune learned basic water safety", "a life skill can prevent a family tragedy", "drowning", "đuối nước"),
    ("Đèn đường năng lượng mặt trời", "a fishing village", "local technicians", "they", "their",
     "dark lanes made night travel unsafe for women and children", "installed solar street lights along the main lanes",
     "residents felt safer and evening markets stayed open longer", "light brings both safety and opportunity", "lanes", "ngõ nhỏ, đường làng"),
    ("Vườn thuốc nam", "a hillside village", "traditional healers", "they", "their",
     "medicinal plants were disappearing from the forest", "created a garden preserving fifty kinds of medicinal herbs",
     "young people learned traditional medicine and the plants survived", "knowledge and nature must be preserved together", "medicinal", "có tính dược liệu, chữa bệnh"),
    ("Kết nối internet cho đảo", "a small offshore island", "telecommunication engineers", "they", "their",
     "island students could not join online lessons", "installed a wireless link and a free learning room with computers",
     "island children studied with mainland teachers every week", "distance matters less when connection arrives", "offshore", "ngoài khơi, xa bờ"),
    ("Sân khấu kịch học đường", "a secondary school", "literature teachers", "they", "their",
     "students found classic literature distant and boring", "adapted famous stories into short plays performed by students",
     "students understood the works deeply and loved performing them", "acting a story is a way of reading it", "adapted", "chuyển thể"),
    ("Bảo vệ san hô", "a diving tourism area", "boat operators", "they", "their",
     "anchors and plastic waste were damaging coral reefs", "installed mooring buoys and banned plastic on tour boats",
     "coral began to recover and fish populations increased", "tourism must protect what tourists come to see", "mooring", "neo đậu (thuyền)"),
    ("Chăm sóc sức khỏe tinh thần", "a large high school", "school counsellors", "they", "their",
     "students hid stress and anxiety because they feared judgement", "opened a quiet room and trained peer listeners",
     "students sought help earlier and felt less alone", "asking for help is a sign of strength", "judgement", "sự phán xét"),
    ("Cà phê bền vững", "a highland district", "coffee farmers", "they", "their",
     "chemical fertilisers were damaging soil and water", "switched to organic compost and planted shade trees among coffee bushes",
     "soil improved and buyers paid higher prices for clean coffee", "healthy soil produces lasting income", "fertilisers", "phân bón"),
    ("Đường sắt di sản", "a mountain railway town", "railway workers", "they", "their",
     "an old mountain railway was about to be abandoned", "restored the trains and trained local guides for tourists",
     "the railway became a famous attraction employing many residents", "old infrastructure can gain a new life", "restored", "khôi phục, trùng tu"),
    ("Lớp học ngoài trời", "a primary school near a forest", "young teachers", "they", "their",
     "children spent all day indoors and knew little about nature", "held science lessons in the forest every week",
     "children identified trees and insects and loved science more", "nature is the oldest and richest textbook", "identified", "nhận diện, xác định"),
    ("Hiến máu tình nguyện", "a provincial hospital", "medical students", "they", "their",
     "the blood bank often ran short during holidays", "organised regular donation days at universities and offices",
     "the hospital always had enough blood for emergencies", "a small gift can save a stranger's life", "donation", "sự hiến tặng, quyên góp"),
    ("Mái nhà xanh", "a hot city centre", "building owners", "they", "their",
     "concrete roofs made buildings extremely hot in summer", "planted grass and vegetables on rooftops",
     "indoor temperatures fell and residents harvested fresh vegetables", "a roof can cool a building and feed a family", "harvested", "thu hoạch"),
    ("Ngăn chặn bắt nạt học đường", "a secondary school", "student leaders", "they", "their",
     "some students were bullied online and afraid to tell adults", "created an anonymous reporting box and kindness campaigns",
     "bullying cases were handled early and students felt safer", "a school culture of kindness protects everyone", "anonymous", "ẩn danh, giấu tên"),
    ("Giữ nước cho ruộng bậc thang", "a terraced rice region", "rice farmers", "they", "their",
     "dry seasons left terraced fields without enough water", "repaired ancient canals and shared water by a fair schedule",
     "rice yields became stable even in dry years", "cooperation keeps shared resources alive", "terraced", "bậc thang (ruộng)"),
    ("Phòng cháy rừng", "a pine forest district", "forest rangers", "they", "their",
     "dry-season fires destroyed large areas of forest", "built watchtowers and taught villagers fire prevention",
     "fires were detected early and losses fell dramatically", "prevention is cheaper than restoration", "detected", "phát hiện"),
    ("Chợ đêm văn hóa", "an old quarter", "street vendors", "they", "their",
     "traditional street food stalls were disappearing", "organised a night market celebrating local dishes and crafts",
     "visitors returned and young vendors learned family recipes", "food carries the memory of a place", "stalls", "quầy hàng, sạp hàng"),
    ("Robot hỗ trợ nông dân", "an agricultural university", "engineering students", "they", "their",
     "farmers spent long hours spraying crops by hand", "built a small robot that sprays precisely and saves chemicals",
     "farmers saved time and reduced chemical use", "technology should serve the people who feed us", "precisely", "một cách chính xác"),
    ("Dạy bơi và sơ cứu", "a coastal school", "Red Cross volunteers", "they", "their",
     "few residents knew first aid for drowning or injuries", "trained teachers and students in first aid every term",
     "several lives were saved by trained students", "preparedness turns bystanders into rescuers", "bystanders", "người đứng xem, người qua đường"),
    ("Thư pháp cho giới trẻ", "a cultural centre", "calligraphy masters", "they", "their",
     "young people rarely wrote by hand and knew little calligraphy", "offered free weekend classes mixing calligraphy with design",
     "students created beautiful artworks for Tet celebrations", "old skills flourish when they meet new creativity", "flourish", "phát triển mạnh, nở rộ"),
    ("Bảo tồn chim di cư", "a wetland reserve", "bird watchers", "they", "their",
     "migratory birds were hunted and their wetland was shrinking", "patrolled the wetland and guided eco-tours for visitors",
     "bird numbers recovered and tourism income grew", "watching wildlife can be worth more than hunting it", "migratory", "di cư (chim)"),
    ("Học nghề cho thanh niên", "an industrial town", "vocational teachers", "they", "their",
     "many school leavers had no practical skills for jobs", "opened free courses in welding, electronics and cooking",
     "most graduates found stable work within six months", "skills open doors that certificates alone cannot", "vocational", "thuộc dạy nghề"),
    ("Giảm nhựa dùng một lần", "a beach resort town", "hotel managers", "they", "their",
     "plastic bottles and bags polluted the beach", "provided water refill stations and cloth bags for guests",
     "plastic waste on the beach fell by half", "convenience and cleanliness can go together", "refill", "nạp lại, làm đầy lại"),
    ("Câu chuyện người giữ đèn biển", "a rocky island", "a lighthouse keeper", "he", "his",
     "ships often lost their way near the rocky coast at night", "kept the lighthouse burning through storms for forty years",
     "countless sailors reached harbour safely", "quiet dedication can guide many lives", "dedication", "sự tận tâm, cống hiến"),
    ("Bà giáo làng", "a remote village", "an elderly teacher", "she", "her",
     "many village children could not read or write", "taught free evening classes under a banyan tree for thirty years",
     "generations of villagers became literate and sent their children to school", "one teacher can change the fate of a village", "literate", "biết đọc biết viết"),
    ("Đội bóng nữ làng chài", "a fishing village", "young fisherwomen", "they", "their",
     "girls were told that football was not for them", "formed a women's football team and trained on the beach",
     "the team won the district championship and inspired younger girls", "passion has no gender", "inspired", "truyền cảm hứng"),
    ("Vườn ươm cây giống", "a deforested hillside", "forestry students", "they", "their",
     "bare hills suffered erosion after heavy rain", "grew native seedlings and planted them with local families",
     "green cover returned to the hills within five years", "recovery begins with a single seedling", "seedlings", "cây giống, cây con"),
    ("Ứng dụng nhắc uống thuốc", "a city clinic", "young programmers", "they", "their",
     "elderly patients often forgot to take their medicine", "created a simple app with large letters and voice reminders",
     "patients took medicine regularly and hospital visits decreased", "good design respects the user's needs", "reminders", "lời nhắc"),
    ("Hội chợ việc làm cho người khuyết tật", "a provincial capital", "social workers", "they", "their",
     "disabled people struggled to find suitable employment", "organised a job fair connecting them with inclusive employers",
     "hundreds of disabled workers found stable jobs", "ability matters more than disability", "inclusive", "bao hàm, hòa nhập"),
    ("Giữ gìn tiếng mẹ đẻ", "an ethnic minority village", "village elders", "they", "their",
     "children were forgetting their mother tongue", "told traditional stories and taught songs in the local language every weekend",
     "children spoke both languages proudly", "a language lives when children speak it", "mother tongue", "tiếng mẹ đẻ"),
]

PASSAGE_TEMPLATES = [
    ("In {place}, {subject} noticed a serious problem: {challenge}. "
     "At first, some people doubted that anything could change. "
     "Instead of waiting for help, {pronoun} {action}. "
     "The work was not always easy, but support from the community gradually grew. "
     "Within a few years, {outcome}. "
     "Their experience shows that {lesson}."),
    ("{Subject} in {place} faced a difficult situation because {challenge}. "
     "Rather than accept the problem, {pronoun} decided to act and {action}. "
     "Progress was slow at the beginning, yet nobody gave up. "
     "As a result, {outcome}. "
     "The story is now often told as an example that {lesson}."),
    ("A few years ago, life in {place} was affected by one main difficulty: {challenge}. "
     "{Subject} believed the situation could improve, so {pronoun} {action}. "
     "Neighbours who had been sceptical began to join in. "
     "Eventually, {outcome}. "
     "Above all, the project proved that {lesson}."),
    ("When {subject} in {place} realised that {challenge}, {pronoun} chose not to remain passive. "
     "Working together step by step, {pronoun} {action}. "
     "There were setbacks, especially in the first months, but the group learned from each one. "
     "In time, {outcome}. "
     "For many people, the clearest lesson is that {lesson}."),
    ("The story begins in {place}, where {challenge}. "
     "{Subject} discussed the problem openly and agreed on a plan: {pronoun} {action}. "
     "What started as a small effort soon attracted wider support. "
     "By the end of the second year, {outcome}. "
     "It is a reminder that {lesson}."),
    ("In {place}, an everyday problem had lasted for years: {challenge}. "
     "{Subject} decided that waiting was no longer an option, so {pronoun} {action}. "
     "The change did not happen overnight, but steady effort brought visible results. "
     "Today, {outcome}. "
     "Their journey demonstrates that {lesson}."),
]

VOCAB_DISTRACTORS = ["phá hủy, làm hỏng", "bỏ qua, phớt lờ", "trì hoãn, làm chậm lại",
                     "che giấu, giấu kín", "làm cho đắt đỏ hơn", "chia rẽ, tách ra",
                     "làm cho ồn ào hơn", "thu hẹp, làm nhỏ lại", "làm cho nguy hiểm hơn",
                     "giữ nguyên không thay đổi", "đo lường, tính toán", "mô tả chi tiết"]


def reading_pool():
    """Trả về list 60 bộ đọc hiểu: (chủ đề, passage, [4 câu MCQ nội bộ])."""
    sets = []
    n = len(READING_TOPICS)
    for i, (topic, place, subject, pronoun, poss, challenge, action,
            outcome, lesson, vocab, vocab_meaning) in enumerate(READING_TOPICS):
        tmpl = PASSAGE_TEMPLATES[i % len(PASSAGE_TEMPLATES)]
        passage = tmpl.format(
            place=place, subject=subject, Subject=subject[0].upper() + subject[1:],
            pronoun=pronoun, challenge=challenge, action=action,
            outcome=outcome, lesson=lesson)
        # Câu hỏi: ý chính / chi tiết hành động / suy luận bài học / từ vựng
        others = [READING_TOPICS[(i + k) % n] for k in (7, 19, 31)]
        q_main = mcq(
            f"What is the main idea of the passage about {subject} in {place}?",
            f"How {subject} dealt with a local problem and what changed as a result",
            [f"How {o[2]} in {o[1]} dealt with a local problem" for o in others],
            f"Đoạn văn kể việc {subject} đối mặt với khó khăn ({challenge}), hành động cụ thể và kết quả đạt được. "
            "Vì vậy ý chính là cách họ giải quyết vấn đề địa phương và sự thay đổi sau đó; các lựa chọn còn lại nói về chủ thể/nơi chốn khác không có trong bài.",
            "Đọc hiểu")
        q_detail = mcq(
            f"According to the passage, what did {subject} in {place} do?",
            action[0].upper() + action[1:],
            [o[6][0].upper() + o[6][1:] for o in others],
            f"Chi tiết trong bài nêu rõ hành động: '{action}'. Các lựa chọn còn lại là hành động của những câu chuyện khác, không xuất hiện trong đoạn văn này.",
            "Đọc hiểu")
        q_infer = mcq(
            f"What lesson can be inferred from the story of {subject} in {place}?",
            lesson[0].upper() + lesson[1:],
            [o[8][0].upper() + o[8][1:] for o in others],
            f"Câu kết của đoạn văn rút ra bài học: '{lesson}'. Đây là suy luận đúng nhất từ toàn bộ câu chuyện; "
            "các lựa chọn còn lại thuộc về những chủ đề khác và không được đoạn văn ủng hộ.",
            "Đọc hiểu")
        vdist = [d for d in VOCAB_DISTRACTORS if d != vocab_meaning]
        q_vocab = mcq(
            f"The word \"{vocab}\" in the passage is closest in meaning to ___.",
            vocab_meaning,
            [vdist[i % len(vdist)], vdist[(i + 3) % len(vdist)], vdist[(i + 6) % len(vdist)]],
            f"Trong ngữ cảnh đoạn văn, '{vocab}' có nghĩa là '{vocab_meaning}'. "
            "Hãy dựa vào câu chứa từ và mạch ý xung quanh để đoán nghĩa thay vì dịch từng chữ rời rạc.",
            "Đọc hiểu")
        sets.append((topic, passage, [q_main, q_detail, q_infer, q_vocab]))
    return sets


# ============================================================ VIẾT LẠI CÂU
# (câu gốc, gợi ý bắt đầu, đáp án mẫu, giải thích tiếng Việt)

REWRITES = [
    # Despite <-> Although
    ("Despite being tired, she finished her homework.", "Although",
     "Although she was tired, she finished her homework.",
     "Despite + V-ing/danh từ đổi thành Although + mệnh đề (chủ ngữ + động từ). 'Being tired' thành 'she was tired', nghĩa không đổi."),
    ("Although it rained heavily, the match continued.", "Despite",
     "Despite the heavy rain, the match continued.",
     "Although + mệnh đề đổi thành Despite + cụm danh từ: 'it rained heavily' thành 'the heavy rain'."),
    ("In spite of his poverty, he was generous to others.", "Although",
     "Although he was poor, he was generous to others.",
     "In spite of + danh từ sở hữu đổi thành Although + mệnh đề: 'his poverty' thành 'he was poor'."),
    ("Despite the traffic jam, we arrived on time.", "Although",
     "Although there was a traffic jam, we arrived on time.",
     "Despite + cụm danh từ đổi thành Although + mệnh đề đầy đủ 'there was a traffic jam'."),
    ("Although she is young, she is very independent.", "Despite",
     "Despite her youth, she is very independent.",
     "Although she is young -> Despite her youth (danh từ). Chú ý đổi tính từ young thành danh từ youth."),
    ("Despite working hard, he did not pass the exam.", "Although",
     "Although he worked hard, he did not pass the exam.",
     "Despite + V-ing đổi thành Although + chủ ngữ + động từ quá khứ 'he worked hard'."),
    # Too / enough / so...that
    ("He is too young to drive a car.", "He is so",
     "He is so young that he cannot drive a car.",
     "Too + tính từ + to V = so + tính từ + that + chủ ngữ + cannot + V. Nghĩa: quá trẻ nên không thể lái xe."),
    ("The tea is too hot for me to drink.", "The tea is so",
     "The tea is so hot that I cannot drink it.",
     "Too hot for me to drink đổi thành so hot that I cannot drink it; nhớ thêm tân ngữ 'it'."),
    ("She is old enough to travel alone.", "She is not too",
     "She is not too young to travel alone.",
     "Old enough to do = not too young to do (đủ tuổi = không quá trẻ). Dùng tính từ trái nghĩa young với not too."),
    ("The box is so heavy that I cannot lift it.", "The box is too",
     "The box is too heavy for me to lift.",
     "So heavy that I cannot lift it đổi thành too heavy for me to lift; bỏ tân ngữ it sau lift."),
    ("He speaks so fast that we cannot understand him.", "He speaks too",
     "He speaks too fast for us to understand.",
     "So + trạng từ + that...cannot đổi thành too + trạng từ + for somebody + to V."),
    ("It was such a difficult exam that few students passed.", "The exam was so",
     "The exam was so difficult that few students passed.",
     "Such a/an + tính từ + danh từ + that đổi thành so + tính từ + that, chủ ngữ là danh từ 'the exam'."),
    # So sánh
    ("Mai is taller than Lan.", "Lan is not",
     "Lan is not as tall as Mai.",
     "A is taller than B đổi thành B is not as tall as A (so sánh bằng phủ định)."),
    ("This book is more interesting than that one.", "That book is not",
     "That book is not as interesting as this one.",
     "Đảo chủ ngữ và dùng not as + tính từ + as để giữ nguyên nghĩa so sánh hơn."),
    ("No student in the class is taller than Nam.", "Nam is",
     "Nam is the tallest student in the class.",
     "No + danh từ + is + so sánh hơn + than đổi thành so sánh nhất: Nam is the tallest..."),
    ("She sings better than anyone else in the school.", "She is",
     "She is the best singer in the school.",
     "So sánh hơn với anyone else đổi thành so sánh nhất, đổi động từ sings thành danh từ singer."),
    ("Learning English is not as difficult as learning Chinese.", "Learning Chinese is",
     "Learning Chinese is more difficult than learning English.",
     "Not as difficult as đảo lại thành more difficult than với chủ ngữ đổi chỗ."),
    ("He runs faster than I do.", "I do not run",
     "I do not run as fast as he does.",
     "Đảo chủ ngữ, dùng not + động từ + as + trạng từ + as: I do not run as fast as he does."),
    # Bị động
    ("They built this bridge in 1990.", "This bridge",
     "This bridge was built in 1990.",
     "Bị động quá khứ đơn: was/were + phân từ quá khứ. Tân ngữ 'this bridge' lên làm chủ ngữ."),
    ("Someone has stolen my bicycle.", "My bicycle",
     "My bicycle has been stolen.",
     "Bị động hiện tại hoàn thành: has/have been + phân từ quá khứ."),
    ("The teacher will check our homework tomorrow.", "Our homework",
     "Our homework will be checked tomorrow.",
     "Bị động tương lai: will be + phân từ quá khứ; có thể bỏ 'by the teacher' vì không quan trọng."),
    ("People speak English all over the world.", "English",
     "English is spoken all over the world.",
     "Bị động hiện tại đơn: is/are + phân từ quá khứ. Chủ ngữ English số ít nên dùng is spoken."),
    ("They are repairing the road at the moment.", "The road",
     "The road is being repaired at the moment.",
     "Bị động hiện tại tiếp diễn: is/are being + phân từ quá khứ."),
    ("You must finish this work today.", "This work",
     "This work must be finished today.",
     "Bị động với modal: must be + phân từ quá khứ."),
    ("She gave me a beautiful present.", "I",
     "I was given a beautiful present.",
     "Động từ hai tân ngữ: tân ngữ chỉ người 'me' lên làm chủ ngữ bị động 'I was given...'."),
    ("They made him wait for two hours.", "He",
     "He was made to wait for two hours.",
     "Make somebody do đổi bị động thành be made to do (thêm 'to' trước động từ). Đây là điểm hay thi."),
    # Tường thuật
    ("\"I am busy now,\" she said.", "She said",
     "She said that she was busy then.",
     "Tường thuật: am -> was, now -> then, đổi I thành she theo người nói."),
    ("\"Where do you live?\" he asked me.", "He asked me",
     "He asked me where I lived.",
     "Câu hỏi Wh- tường thuật: từ hỏi + chủ ngữ + động từ lùi thì, không đảo ngữ, không dấu hỏi."),
    ("\"Do you like coffee?\" she asked him.", "She asked him",
     "She asked him if he liked coffee.",
     "Câu hỏi Yes/No tường thuật dùng if/whether + mệnh đề trần thuật lùi thì."),
    ("\"Do not make noise,\" the teacher said to us.", "The teacher told us",
     "The teacher told us not to make noise.",
     "Mệnh lệnh phủ định tường thuật: told somebody not to do something."),
    ("\"I will help you tomorrow,\" he said to me.", "He told me",
     "He told me that he would help me the next day.",
     "Will -> would, tomorrow -> the next day, đổi đại từ theo người nói/nghe."),
    ("\"Please open the window,\" she said to him.", "She asked him",
     "She asked him to open the window.",
     "Yêu cầu lịch sự tường thuật: asked somebody to do something."),
    # Điều kiện / unless / wish
    ("If you do not study hard, you will fail the exam.", "Unless",
     "Unless you study hard, you will fail the exam.",
     "Unless = if...not. Bỏ not trong mệnh đề điều kiện khi dùng unless, nghĩa giữ nguyên."),
    ("Unless it rains, we will have a picnic.", "If",
     "If it does not rain, we will have a picnic.",
     "Unless it rains đổi thành If it does not rain."),
    ("I do not know her address, so I cannot write to her.", "If",
     "If I knew her address, I could write to her.",
     "Sự thật hiện tại phủ định đổi thành điều kiện loại 2: If + quá khứ đơn, would/could + nguyên thể."),
    ("She did not study hard, so she failed the exam.", "If",
     "If she had studied hard, she would not have failed the exam.",
     "Sự thật quá khứ đổi thành điều kiện loại 3: If + had + phân từ, would have + phân từ (phủ định đảo nghĩa)."),
    ("I regret not learning English earlier.", "I wish",
     "I wish I had learned English earlier.",
     "Regret not doing đổi thành wish + quá khứ hoàn thành để tiếc nuối việc quá khứ."),
    ("It is a pity that I cannot swim.", "I wish",
     "I wish I could swim.",
     "Tiếc nuối khả năng hiện tại: wish + could + động từ nguyên thể."),
    ("He does not have a car, so he takes the bus.", "If",
     "If he had a car, he would not take the bus.",
     "Điều kiện loại 2 không có thật ở hiện tại: If he had..., he would not..."),
    ("Without your help, I would have failed.", "If",
     "If you had not helped me, I would have failed.",
     "Without + danh từ đổi thành If + mệnh đề phủ định quá khứ hoàn thành."),
    # Because / because of, so that / in order to
    ("Because it rained heavily, the match was cancelled.", "Because of",
     "Because of the heavy rain, the match was cancelled.",
     "Because + mệnh đề đổi thành Because of + cụm danh từ 'the heavy rain'."),
    ("He failed the exam because he was lazy.", "Because of",
     "Because of his laziness, he failed the exam.",
     "Because he was lazy -> Because of his laziness (đổi tính từ lazy thành danh từ laziness)."),
    ("She studied hard in order to pass the exam.", "She studied hard so that",
     "She studied hard so that she could pass the exam.",
     "In order to + V đổi thành so that + chủ ngữ + could + V (quá khứ)."),
    ("He left early so that he could catch the train.", "He left early in order",
     "He left early in order to catch the train.",
     "So that + chủ ngữ + could đổi thành in order to + động từ nguyên thể khi cùng chủ ngữ."),
    ("Due to the fog, the flight was delayed.", "Because",
     "Because it was foggy, the flight was delayed.",
     "Due to + danh từ đổi thành Because + mệnh đề 'it was foggy'."),
    # Used to / prefer / suggest / prevent / succeed
    ("He no longer smokes.", "He used",
     "He used to smoke.",
     "No longer + động từ đổi thành used to + nguyên thể (thói quen quá khứ nay đã bỏ)."),
    ("She lived in Hue when she was a child, but now she lives in Hanoi.", "She used",
     "She used to live in Hue when she was a child.",
     "Thói quen/trạng thái quá khứ không còn nữa dùng used to + nguyên thể."),
    ("I prefer tea to coffee.", "I would rather",
     "I would rather drink tea than coffee.",
     "Prefer something to something đổi thành would rather do something than do something."),
    ("\"Why don't we go to the cinema?\" he said.", "He suggested",
     "He suggested going to the cinema.",
     "Gợi ý Why don't we...? tường thuật bằng suggest + V-ing."),
    ("\"Let's visit the museum,\" she said.", "She suggested",
     "She suggested visiting the museum.",
     "Let's... đổi thành suggest + V-ing khi tường thuật gợi ý."),
    ("The rain prevented us from going out.", "The rain stopped",
     "The rain stopped us from going out.",
     "Prevent somebody from doing = stop somebody from doing (ngăn ai làm gì)."),
    ("He managed to pass the difficult exam.", "He succeeded",
     "He succeeded in passing the difficult exam.",
     "Manage to do = succeed in doing (xoay xở/thành công làm được việc)."),
    ("She advised me to study harder.", "She said",
     "She said that I should study harder.",
     "Advise somebody to do có thể viết lại bằng said that somebody should do."),
    # Suy đoán modal perfect
    ("I am sure he missed the bus.", "He must",
     "He must have missed the bus.",
     "Chắc chắn về việc quá khứ dùng must have + phân từ quá khứ."),
    ("It is impossible that she sent the letter.", "She can't",
     "She can't have sent the letter.",
     "Không thể đã xảy ra trong quá khứ dùng can't have + phân từ quá khứ."),
    ("Perhaps he forgot about the meeting.", "He may",
     "He may have forgotten about the meeting.",
     "Có lẽ đã xảy ra dùng may/might have + phân từ quá khứ."),
    ("It was wrong of you not to tell me earlier.", "You should",
     "You should have told me earlier.",
     "Trách việc lẽ ra nên làm dùng should have + phân từ quá khứ."),
    # Câu chẻ / mệnh đề quan hệ
    ("The manager approved the plan, not the director.", "It was",
     "It was the manager who approved the plan, not the director.",
     "Câu chẻ nhấn mạnh chủ ngữ chỉ người: It was + người + who + động từ."),
    ("She found the rare book in the library.", "It was in the library",
     "It was in the library that she found the rare book.",
     "Câu chẻ nhấn mạnh nơi chốn: It was + nơi chốn + that + mệnh đề."),
    ("The man is our teacher. He is standing by the door.", "The man",
     "The man who is standing by the door is our teacher.",
     "Nối hai câu bằng mệnh đề quan hệ who thay cho chủ ngữ chỉ người ở câu thứ hai."),
    ("The book is very interesting. I bought it yesterday.", "The book",
     "The book which I bought yesterday is very interesting.",
     "Nối câu bằng which/that thay cho tân ngữ chỉ vật 'it'."),
    ("She is the girl. Her father is a famous doctor.", "She is the girl",
     "She is the girl whose father is a famous doctor.",
     "Sở hữu dùng whose + danh từ để nối hai câu."),
    # Đảo ngữ
    ("He had hardly arrived home when it started to rain.", "Hardly",
     "Hardly had he arrived home when it started to rain.",
     "Đảo ngữ: Hardly + had + chủ ngữ + phân từ + when + quá khứ đơn."),
    ("She did not realise the danger until she saw the fire.", "Not until",
     "Not until she saw the fire did she realise the danger.",
     "Đảo ngữ Not until + mệnh đề + did + chủ ngữ + nguyên thể."),
    ("We had no sooner left the house than it began to snow.", "No sooner",
     "No sooner had we left the house than it began to snow.",
     "Đảo ngữ: No sooner + had + chủ ngữ + phân từ + than + quá khứ đơn."),
    ("He rarely makes mistakes in his work.", "Rarely",
     "Rarely does he make mistakes in his work.",
     "Trạng từ hạn chế Rarely đầu câu kéo theo đảo ngữ does + chủ ngữ + nguyên thể."),
    # Tính từ <-> trạng từ, danh từ <-> động từ
    ("She is a careful driver.", "She drives",
     "She drives carefully.",
     "Tính từ careful bổ nghĩa danh từ driver đổi thành trạng từ carefully bổ nghĩa động từ drives."),
    ("He gave a clear explanation of the problem.", "He explained",
     "He explained the problem clearly.",
     "Danh từ explanation đổi thành động từ explained, tính từ clear thành trạng từ clearly."),
    ("She made a decision to leave early.", "She decided",
     "She decided to leave early.",
     "Make a decision đổi thành động từ decide, câu ngắn gọn và tự nhiên hơn."),
    ("He is a good singer.", "He sings",
     "He sings well.",
     "Tính từ good + danh từ singer đổi thành động từ sings + trạng từ well (không dùng goodly)."),
    # It's time / worth / have something done
    ("We should go home now.", "It is time",
     "It is time we went home.",
     "It's time + chủ ngữ + quá khứ đơn (giả định) = đã đến lúc phải làm."),
    ("This museum is worth visiting.", "It is worth",
     "It is worth visiting this museum.",
     "Be worth + V-ing giữ nguyên khi đổi chủ ngữ giả It."),
    ("A mechanic repaired my car yesterday.", "I had",
     "I had my car repaired yesterday.",
     "Sai khiến bị động: have something done = nhờ người khác làm việc gì cho mình."),
    ("Someone will cut her hair tomorrow.", "She will have",
     "She will have her hair cut tomorrow.",
     "Have something done ở tương lai: will have + tân ngữ + phân từ quá khứ."),
    # Câu hỏi tường thuật / mệnh lệnh
    ("\"How old are you?\" she asked him.", "She asked him",
     "She asked him how old he was.",
     "Câu hỏi Wh- tường thuật: từ hỏi + chủ ngữ + động từ lùi thì."),
    ("\"Have you finished your homework?\" mother asked me.", "My mother asked me",
     "My mother asked me if I had finished my homework.",
     "Câu hỏi Yes/No hiện tại hoàn thành tường thuật: if + chủ ngữ + had + phân từ."),
    # Thêm họ mẫu đa dạng
    ("Although he was ill, he went to work.", "Despite",
     "Despite his illness, he went to work.",
     "Although he was ill -> Despite his illness (đổi tính từ ill thành danh từ illness)."),
    ("Despite her age, she is very active.", "Although",
     "Although she is old, she is very active.",
     "Despite her age -> Although she is old; nghĩa tương phản được giữ nguyên."),
    ("The film was so boring that we left early.", "It was such",
     "It was such a boring film that we left early.",
     "So + tính từ + that đổi thành such a/an + tính từ + danh từ + that."),
    ("She is such a kind person that everyone loves her.", "She is so",
     "She is so kind that everyone loves her.",
     "Such a kind person that đổi thành so kind that, bỏ danh từ person."),
    ("No one in the team plays better than he does.", "He is",
     "He is the best player in the team.",
     "So sánh hơn với no one đổi thành so sánh nhất the best + danh từ player."),
    ("This is the most interesting book I have ever read.", "I have never",
     "I have never read a more interesting book than this.",
     "So sánh nhất với ever đổi thành never + so sánh hơn: chưa từng đọc cuốn nào hay hơn."),
    ("They will build a new school here next year.", "A new school",
     "A new school will be built here next year.",
     "Bị động tương lai đơn: will be + phân từ quá khứ."),
    ("The manager has just announced a new policy.", "A new policy",
     "A new policy has just been announced.",
     "Bị động hiện tại hoàn thành với just: has just been + phân từ."),
    ("\"I have lost my keys,\" he said.", "He said",
     "He said that he had lost his keys.",
     "Hiện tại hoàn thành lùi thành quá khứ hoàn thành khi tường thuật."),
    ("\"What time does the train leave?\" she asked.", "She asked",
     "She asked what time the train left.",
     "Câu hỏi Wh- tường thuật dùng trật tự trần thuật và lùi thì does leave -> left."),
    ("If she does not hurry, she will miss the train.", "Unless",
     "Unless she hurries, she will miss the train.",
     "If...not đổi thành unless + mệnh đề khẳng định."),
    ("I did not have enough money, so I did not buy the dress.", "If",
     "If I had had enough money, I would have bought the dress.",
     "Điều kiện loại 3: If + had had..., would have bought...; chú ý had had là quá khứ hoàn thành của have."),
    ("Because the weather was bad, we stayed at home.", "Because of",
     "Because of the bad weather, we stayed at home.",
     "Because + mệnh đề đổi thành Because of + cụm danh từ."),
    ("He spoke loudly so that everyone could hear him.", "He spoke loudly in order",
     "He spoke loudly in order for everyone to hear him.",
     "So that + chủ ngữ khác đổi thành in order for somebody to do something."),
    ("She no longer lives in the village.", "She used",
     "She used to live in the village.",
     "No longer lives đổi thành used to live (trạng thái quá khứ nay không còn)."),
    ("I would rather stay at home than go out tonight.", "I prefer",
     "I prefer staying at home to going out tonight.",
     "Would rather do than do đổi thành prefer doing to doing."),
    ("\"How about going for a walk?\" he said.", "He suggested",
     "He suggested going for a walk.",
     "How about + V-ing là gợi ý, tường thuật bằng suggest + V-ing."),
    ("Nothing can stop us from achieving our goal.", "Nothing can prevent",
     "Nothing can prevent us from achieving our goal.",
     "Stop somebody from doing = prevent somebody from doing."),
    ("She succeeded in solving the problem.", "She managed",
     "She managed to solve the problem.",
     "Succeed in doing đổi thành manage to do."),
    ("I am certain that he was at home last night.", "He must",
     "He must have been at home last night.",
     "Chắc chắn về quá khứ dùng must have been."),
    ("Perhaps she missed the train.", "She may",
     "She may have missed the train.",
     "Có lẽ đã xảy ra dùng may have + phân từ quá khứ."),
    ("My grandmother grew the flowers in the garden.", "It was",
     "It was my grandmother who grew the flowers in the garden.",
     "Câu chẻ nhấn mạnh chủ ngữ chỉ người dùng It was...who..."),
    ("The students are preparing for the exam. They are in the library.", "The students",
     "The students who are in the library are preparing for the exam.",
     "Nối câu bằng mệnh đề quan hệ who chỉ người."),
    ("He only understood the problem when the teacher explained it.", "Only when",
     "Only when the teacher explained the problem did he understand it.",
     "Đảo ngữ Only when + mệnh đề + did + chủ ngữ + nguyên thể."),
    ("She seldom visits her hometown.", "Seldom",
     "Seldom does she visit her hometown.",
     "Seldom đầu câu kéo theo đảo ngữ does + chủ ngữ + nguyên thể."),
    ("He is a fluent English speaker.", "He speaks",
     "He speaks English fluently.",
     "Tính từ fluent + danh từ speaker đổi thành động từ speaks + trạng từ fluently."),
    ("She gave a beautiful performance.", "She performed",
     "She performed beautifully.",
     "Danh từ performance đổi thành động từ performed, tính từ beautiful thành trạng từ beautifully."),
    ("You should see a doctor about that cough.", "You had better",
     "You had better see a doctor about that cough.",
     "Had better + nguyên thể dùng để khuyên mạnh, tương đương should trong ngữ cảnh này."),
    ("It is necessary for you to finish the report today.", "You must",
     "You must finish the report today.",
     "It is necessary for somebody to do đổi thành somebody must do."),
    ("Learning a language takes a lot of time.", "It takes",
     "It takes a lot of time to learn a language.",
     "Cấu trúc It takes + thời gian + to V = mất bao lâu để làm gì."),
    ("She spent two hours doing her homework.", "It took",
     "It took her two hours to do her homework.",
     "Spend time doing đổi thành It takes somebody time to do."),
    ("The last time I saw him was two years ago.", "I have not",
     "I have not seen him for two years.",
     "The last time...was + ago đổi thành have not + phân từ + for + khoảng thời gian."),
    ("I started learning English five years ago.", "I have",
     "I have learned English for five years.",
     "Started + ago đổi thành hiện tại hoàn thành + for + khoảng thời gian."),
    ("She has lived here since 2015.", "She started",
     "She started living here in 2015.",
     "Hiện tại hoàn thành + since + mốc thời gian đổi thành started + V-ing + in + năm."),
    ("He is too weak to lift the box.", "He is not",
     "He is not strong enough to lift the box.",
     "Too weak to do đổi thành not strong enough to do (dùng tính từ trái nghĩa)."),
    ("The water is warm enough for us to swim in.", "The water is not too",
     "The water is not too cold for us to swim in.",
     "Warm enough đổi thành not too cold, giữ nguyên nghĩa đủ ấm để bơi."),
    ("Despite the cold weather, they went swimming.", "Although",
     "Although the weather was cold, they went swimming.",
     "Despite + cụm danh từ đổi thành Although + mệnh đề đầy đủ."),
    ("Although he tried hard, he could not win.", "Despite",
     "Despite trying hard, he could not win.",
     "Although + mệnh đề đổi thành Despite + V-ing khi cùng chủ ngữ."),
    ("She asked me, \"Can you help me?\"", "She asked me",
     "She asked me if I could help her.",
     "Câu hỏi Yes/No với can tường thuật: if + chủ ngữ + could."),
    ("\"Don't touch the paintings,\" the guard said to visitors.", "The guard told visitors",
     "The guard told visitors not to touch the paintings.",
     "Mệnh lệnh phủ định tường thuật: told somebody not to do."),
    ("If I were you, I would take the job.", "You should",
     "You should take the job.",
     "If I were you, I would... là cách khuyên, tương đương You should..."),
    ("He did not apologise, so she remained angry.", "If",
     "If he had apologised, she would not have remained angry.",
     "Điều kiện loại 3 đảo nghĩa cả hai vế so với sự thật quá khứ."),
    ("Because she was absent, she missed the lesson.", "Because of",
     "Because of her absence, she missed the lesson.",
     "Because she was absent -> Because of her absence (đổi tính từ absent thành danh từ absence)."),
    ("He worked hard so that his children could have a better life.", "He worked hard in order",
     "He worked hard in order for his children to have a better life.",
     "So that + chủ ngữ khác đổi thành in order for somebody to do."),
    ("They used to play football every afternoon.", "They no longer",
     "They no longer play football every afternoon.",
     "Used to do đổi thành no longer do (thói quen quá khứ nay không còn)."),
    ("I prefer reading books to watching television.", "I would rather",
     "I would rather read books than watch television.",
     "Prefer doing to doing đổi thành would rather do than do."),
    ("\"Let's have a party,\" she said.", "She suggested",
     "She suggested having a party.",
     "Let's... tường thuật bằng suggest + V-ing."),
    ("The fence prevents children from running into the road.", "The fence stops",
     "The fence stops children from running into the road.",
     "Prevent somebody from doing = stop somebody from doing."),
    ("He managed to escape from the burning house.", "He succeeded",
     "He succeeded in escaping from the burning house.",
     "Manage to do đổi thành succeed in doing."),
    ("It is possible that she has already left.", "She may",
     "She may have already left.",
     "Có thể đã xảy ra dùng may have + phân từ, already đứng giữa have và phân từ."),
    ("You were wrong to shout at her.", "You should not",
     "You should not have shouted at her.",
     "Trách việc đã làm sai dùng should not have + phân từ quá khứ."),
    ("The director signed the contract yesterday.", "It was",
     "It was the director who signed the contract yesterday.",
     "Câu chẻ nhấn mạnh chủ ngữ chỉ người: It was...who..."),
    ("I met a man. He can speak five languages.", "I met a man",
     "I met a man who can speak five languages.",
     "Nối câu bằng who thay cho chủ ngữ chỉ người."),
    ("She had just sat down when the phone rang.", "Hardly",
     "Hardly had she sat down when the phone rang.",
     "Đảo ngữ Hardly + had + chủ ngữ + phân từ + when..."),
    ("He never tells lies.", "Never",
     "Never does he tell lies.",
     "Never đầu câu kéo theo đảo ngữ does + chủ ngữ + nguyên thể."),
    ("She is a quick learner.", "She learns",
     "She learns quickly.",
     "Tính từ quick + danh từ learner đổi thành động từ learns + trạng từ quickly."),
    ("He made a careful plan for the trip.", "He planned",
     "He planned the trip carefully.",
     "Make a careful plan đổi thành plan + tân ngữ + carefully."),
    ("It is important to protect the environment.", "Protecting",
     "Protecting the environment is important.",
     "Danh động từ V-ing làm chủ ngữ thay cho cấu trúc It is + tính từ + to V."),
    ("To learn a language well takes patience.", "Learning",
     "Learning a language well takes patience.",
     "To-infinitive làm chủ ngữ đổi thành V-ing làm chủ ngữ, nghĩa không đổi."),
    ("She finds it difficult to remember new words.", "Remembering",
     "Remembering new words is difficult for her.",
     "Find it difficult to do đổi thành V-ing is difficult for somebody."),
    ("He is interested in collecting stamps.", "Collecting",
     "Collecting stamps interests him.",
     "Be interested in doing đổi thành Doing something interests somebody."),
    ("The test was easier than we expected.", "The test was not",
     "The test was not as difficult as we expected.",
     "Easier than đổi thành not as difficult as (dùng tính từ trái nghĩa)."),
    ("She is the most intelligent student in the class.", "No student",
     "No student in the class is more intelligent than she is.",
     "So sánh nhất đổi thành No + danh từ + is + so sánh hơn + than."),
    ("People say that he is a millionaire.", "He is said",
     "He is said to be a millionaire.",
     "Bị động tường thuật: People say that he is... đổi thành He is said to be..."),
    ("They believe that the painting was stolen.", "The painting is believed",
     "The painting is believed to have been stolen.",
     "Bị động tường thuật với việc quá khứ: is believed to have been + phân từ."),
    ("\"I will call you when I arrive,\" she said to me.", "She told me",
     "She told me that she would call me when she arrived.",
     "Tường thuật: will -> would, mệnh đề when cũng lùi thì arrive -> arrived."),
    ("\"Why did you leave early?\" he asked her.", "He asked her",
     "He asked her why she had left early.",
     "Câu hỏi Wh- quá khứ đơn tường thuật lùi thành quá khứ hoàn thành."),
    ("Unless you apologise, she will not forgive you.", "If",
     "If you do not apologise, she will not forgive you.",
     "Unless đổi thành If...not, nghĩa giữ nguyên."),
    ("She was so tired that she fell asleep at her desk.", "She was too",
     "She was too tired to stay awake at her desk.",
     "So tired that fell asleep đổi thành too tired to stay awake, giữ nghĩa quá mệt."),
    ("It was such bad weather that we cancelled the trip.", "The weather was so",
     "The weather was so bad that we cancelled the trip.",
     "Such + danh từ không đếm được + that đổi thành so + tính từ + that."),
    ("He drives more carefully than his brother.", "His brother does not drive",
     "His brother does not drive as carefully as he does.",
     "Đảo chủ ngữ, so sánh hơn trạng từ đổi thành not as + trạng từ + as."),
    ("No river in Vietnam is longer than the Mekong.", "The Mekong is",
     "The Mekong is the longest river in Vietnam.",
     "No + danh từ + is + so sánh hơn đổi thành so sánh nhất."),
    ("Someone is cleaning the classroom now.", "The classroom",
     "The classroom is being cleaned now.",
     "Bị động hiện tại tiếp diễn: is being + phân từ quá khứ."),
    ("They have built a new hospital in our town.", "A new hospital",
     "A new hospital has been built in our town.",
     "Bị động hiện tại hoàn thành: has been + phân từ quá khứ."),
    ("\"Please sit down,\" the teacher said to the students.", "The teacher asked the students",
     "The teacher asked the students to sit down.",
     "Yêu cầu lịch sự tường thuật: asked somebody to do something."),
    ("\"Did you enjoy the film?\" he asked me.", "He asked me",
     "He asked me if I had enjoyed the film.",
     "Câu hỏi Yes/No quá khứ đơn tường thuật: if + chủ ngữ + had + phân từ."),
    ("I regret telling her the secret.", "I wish",
     "I wish I had not told her the secret.",
     "Regret doing đổi thành wish + had not + phân từ (tiếc đã làm)."),
    ("It is a pity that you cannot come to the party.", "I wish",
     "I wish you could come to the party.",
     "Tiếc nuối khả năng hiện tại của người khác: wish + chủ ngữ + could."),
    ("Because he was ill, he stayed at home.", "Because of",
     "Because of his illness, he stayed at home.",
     "Because he was ill -> Because of his illness."),
    ("She saved money in order to buy a house.", "She saved money so that",
     "She saved money so that she could buy a house.",
     "In order to đổi thành so that + chủ ngữ + could."),
    ("He used to be a teacher.", "He is no longer",
     "He is no longer a teacher.",
     "Used to be đổi thành is no longer (trạng thái quá khứ nay không còn)."),
    ("I would prefer to stay at home tonight.", "I would rather",
     "I would rather stay at home tonight.",
     "Would prefer to do đổi thành would rather do (không có to)."),
    ("\"Why don't you take a rest?\" she said to him.", "She suggested",
     "She suggested that he should take a rest.",
     "Gợi ý cho người khác tường thuật: suggest that somebody should do."),
    ("Heavy rain stopped the match from continuing.", "Heavy rain prevented",
     "Heavy rain prevented the match from continuing.",
     "Stop something from doing = prevent something from doing."),
    ("She managed to finish the work on time.", "She succeeded",
     "She succeeded in finishing the work on time.",
     "Manage to do đổi thành succeed in doing."),
    ("Perhaps they have moved to another city.", "They may",
     "They may have moved to another city.",
     "Có lẽ đã xảy ra dùng may have + phân từ quá khứ."),
    ("It was not necessary for you to buy so much food, but you did.", "You needn't",
     "You needn't have bought so much food.",
     "Đã làm việc không cần thiết dùng needn't have + phân từ."),
    ("Mai won the first prize, not Lan.", "It was",
     "It was Mai who won the first prize, not Lan.",
     "Câu chẻ nhấn mạnh chủ ngữ chỉ người: It was...who..."),
    ("The woman is my aunt. She is wearing a red dress.", "The woman",
     "The woman who is wearing a red dress is my aunt.",
     "Nối câu bằng mệnh đề quan hệ who chỉ người."),
    ("We did not go out until the rain stopped.", "Not until",
     "Not until the rain stopped did we go out.",
     "Đảo ngữ Not until + mệnh đề + did + chủ ngữ + nguyên thể."),
    ("She little realised how much she would miss her family.", "Little",
     "Little did she realise how much she would miss her family.",
     "Little đầu câu kéo theo đảo ngữ did + chủ ngữ + nguyên thể."),
    ("He is a careful listener.", "He listens",
     "He listens carefully.",
     "Tính từ careful + danh từ listener đổi thành động từ listens + trạng từ carefully."),
    ("She gave a polite answer.", "She answered",
     "She answered politely.",
     "Give a polite answer đổi thành answer + politely."),
    ("It is easy to learn English with practice.", "Learning",
     "Learning English with practice is easy.",
     "V-ing làm chủ ngữ thay cho It is easy to V."),
    ("He finds it interesting to read history books.", "Reading",
     "Reading history books is interesting to him.",
     "Find it interesting to do đổi thành V-ing is interesting to somebody."),
    ("The journey was longer than we thought.", "The journey was not",
     "The journey was not as short as we thought.",
     "Longer than đổi thành not as short as (tính từ trái nghĩa)."),
    ("She is the best singer in the school.", "No singer",
     "No singer in the school is better than she is.",
     "So sánh nhất đổi thành No + danh từ + is + so sánh hơn + than."),
    ("People think that he stole the money.", "He is thought",
     "He is thought to have stolen the money.",
     "Bị động tường thuật việc quá khứ: is thought to have + phân từ."),
    ("They expect that the price will rise.", "The price is expected",
     "The price is expected to rise.",
     "Bị động tường thuật: is expected to + nguyên thể."),
]


def rewrite_pool():
    G = []
    for original, cue, answer, expl in REWRITES:
        G.append({
            "prompt": (f"Viết lại câu sau sao cho nghĩa không đổi, bắt đầu bằng từ/cụm từ gợi ý.\n"
                       f"Câu gốc: {original}\nBắt đầu: {cue} ..."),
            "answer": answer,
            "explanation": expl + f" Câu hoàn chỉnh: {answer}",
            "title": "Viết lại câu",
        })
    return G


# ============================================================ VIẾT ĐOẠN VĂN
# (đề bài tiếng Anh, luận điểm, lý do 1, lý do 2, ví dụ, kết luận)

WRITING_TOPICS = [
    ("the importance of learning English nowadays",
     "learning English is essential in the modern world",
     "it opens doors to better education and jobs, because many universities and companies require English",
     "it helps people communicate with others from different cultures when travelling or working online",
     "a Vietnamese student who speaks English well can apply for international scholarships and read scientific books in the original language",
     "students should invest time in English every day, not only before exams"),
    ("the benefits of reading books regularly",
     "reading books regularly brings great benefits to students",
     "it expands vocabulary and improves writing skills in a natural way",
     "it develops imagination and helps readers understand other people's lives",
     "students who read twenty minutes a day usually write richer essays and speak with more confidence",
     "every student should make reading a daily habit"),
    ("whether students should wear school uniforms",
     "students should wear school uniforms",
     "uniforms create equality, so rich and poor students look the same at school",
     "they save time and money because students do not need to choose fashionable clothes every morning",
     "in many schools, uniforms also help teachers recognise students easily during trips",
     "the advantages of uniforms clearly outweigh their disadvantages"),
    ("the advantages and disadvantages of social media for teenagers",
     "social media is useful for teenagers if it is used wisely",
     "it helps them keep in touch with friends and learn new things from educational pages",
     "however, spending too much time online can harm their eyes, sleep and concentration",
     "a teenager who checks his phone all night will feel tired and learn poorly the next day",
     "teenagers should limit screen time and use social media for positive purposes"),
    ("why protecting the environment is everyone's responsibility",
     "protecting the environment is the responsibility of every person",
     "human activities such as burning fossil fuels and throwing plastic waste are damaging the planet",
     "small actions by millions of people, like recycling and saving electricity, create a huge effect",
     "if every family planted one tree a year, cities would become greener and cooler",
     "we must act now to leave a clean planet for future generations"),
    ("the benefits of doing regular exercise",
     "regular exercise is one of the best habits for a healthy life",
     "it strengthens the heart and muscles and helps control weight",
     "it reduces stress and improves mood and sleep",
     "students who play sports after school usually concentrate better in class",
     "everyone should spend at least thirty minutes a day being active"),
    ("whether homework is necessary for students",
     "homework is necessary, but it should not be excessive",
     "it helps students review lessons and develop independent learning habits",
     "too much homework, however, leaves no time for rest, family and hobbies",
     "a reasonable amount of homework, such as one hour a day, is enough for secondary students",
     "teachers should give meaningful homework instead of large quantities of exercises"),
    ("the importance of teamwork in modern life",
     "teamwork is an essential skill in modern life",
     "complex problems in science, business and technology cannot be solved by one person alone",
     "working in a team teaches communication, patience and respect for different opinions",
     "in a school project, one student may design slides while another presents, and together they achieve more",
     "students should practise teamwork from an early age"),
    ("whether online learning can replace classroom learning",
     "online learning is useful but cannot completely replace classroom learning",
     "it offers flexibility, so learners can study anytime and anywhere",
     "classrooms, however, provide direct interaction, discipline and friendship that screens cannot give",
     "during long online periods, many students felt lonely and lost motivation",
     "the best solution is to combine online tools with real classroom teaching"),
    ("the effects of smartphones on family life",
     "smartphones have both positive and negative effects on family life",
     "they help family members contact each other quickly and share photos and news",
     "they can also reduce face-to-face conversation when everyone looks at a screen during meals",
     "some families now have a rule of no phones at the dinner table to protect family time",
     "families should use phones wisely so that technology connects rather than separates them"),
    ("why learning to cook is a useful life skill",
     "learning to cook is a valuable skill for every young person",
     "it helps people eat healthily and save money instead of buying fast food",
     "cooking for family and friends brings joy and strengthens relationships",
     "a student living far from home can take care of himself if he knows how to cook simple meals",
     "schools and parents should encourage teenagers to learn basic cooking"),
    ("the benefits of travelling to new places",
     "travelling to new places is one of the best forms of education",
     "it helps people understand different cultures, foods and ways of life",
     "it makes travellers more independent and confident in dealing with new situations",
     "a trip to a mountain village can teach city students how farmers live and work",
     "whenever possible, young people should travel and learn from the world"),
    ("whether zoos should exist in modern society",
     "modern zoos should exist only if they truly protect animals",
     "good zoos rescue injured animals and help endangered species breed safely",
     "bad zoos keep animals in small cages purely for entertainment, which is cruel",
     "some zoos have released animals back into nature after caring for them",
     "zoos must focus on conservation and education, not only on profit"),
    ("the importance of saving money from a young age",
     "young people should learn to save money early",
     "saving helps them prepare for emergencies and future plans such as education",
     "the habit of saving teaches patience and careful spending",
     "a student who saves a small amount every week can buy a bicycle or books without borrowing",
     "saving little by little builds both money and character"),
    ("how to keep a healthy lifestyle as a student",
     "students can keep a healthy lifestyle with simple daily habits",
     "eating balanced meals with vegetables and drinking enough water gives the body energy",
     "sleeping seven to eight hours and exercising regularly improves memory and mood",
     "students who sleep well usually remember lessons better than those who stay up all night",
     "health is the foundation of successful learning"),
    ("the role of libraries in the digital age",
     "libraries remain important even in the digital age",
     "they provide free books, computers and quiet study space for everyone, including poor students",
     "librarians help readers find reliable information among countless online sources",
     "many students still go to libraries to study together and borrow books they cannot buy",
     "society should invest in libraries as centres of knowledge and community"),
    ("whether students should have part-time jobs",
     "part-time jobs can benefit students if they do not harm their studies",
     "working teaches responsibility, time management and the value of money",
     "too many working hours, however, make students tired and lower their grades",
     "a student who works a few hours at weekends can gain experience without affecting school",
     "students should choose light part-time work and always put learning first"),
    ("the advantages of living in the countryside",
     "living in the countryside has many advantages",
     "the air is fresh, life is peaceful and people are close to nature",
     "the cost of living is lower and neighbours often help each other like family",
     "children in villages can play outdoors safely and eat fresh food from gardens",
     "the countryside offers a healthy and meaningful way of life"),
    ("the advantages of living in a big city",
     "living in a big city brings many opportunities",
     "cities offer better schools, hospitals and a wide variety of jobs",
     "residents can enjoy museums, cinemas, restaurants and modern transport",
     "a young graduate in a city can find work in technology, business or art more easily",
     "for ambitious young people, the city is a place full of chances"),
    ("why traditional festivals should be preserved",
     "traditional festivals should be preserved for future generations",
     "they keep cultural identity alive and remind people of their history",
     "festivals bring families and communities together in joy and gratitude",
     "during Tet, families reunion, visit ancestors' graves and wish each other luck",
     "preserving festivals means preserving the soul of a nation"),
    ("the effects of advertising on consumers",
     "advertising strongly influences what consumers buy",
     "good advertisements provide useful information about new products and prices",
     "some advertisements, however, persuade people to buy things they do not really need",
     "teenagers may spend a lot of money on fashionable shoes only because celebrities wear them",
     "consumers should think carefully before buying and not believe every advertisement"),
    ("whether video games are harmful to teenagers",
     "video games are not necessarily harmful if teenagers play them in moderation",
     "many games develop quick thinking, teamwork and problem-solving skills",
     "playing for too many hours, however, can damage eyesight, sleep and school results",
     "a teenager who plays one hour after finishing homework is different from one who plays all night",
     "parents and teenagers should agree on reasonable limits for gaming"),
    ("the importance of learning a musical instrument",
     "learning a musical instrument benefits children in many ways",
     "it improves memory, concentration and patience through regular practice",
     "music allows children to express feelings and gain confidence when performing",
     "students who play the piano often do well in mathematics because both require patterns",
     "every child should have a chance to learn music"),
    ("how technology has changed education",
     "technology has transformed education in recent years",
     "students can now access lessons, videos and dictionaries from anywhere with a phone",
     "teachers use interactive boards and online quizzes to make lessons more interesting",
     "a student in a remote village can watch the same science lesson as a student in the capital",
     "technology makes knowledge more equal, but teachers remain irreplaceable"),
    ("why students should learn to manage their time",
     "time management is a key skill for students",
     "planning study time helps students finish homework without stress before deadlines",
     "good time management leaves room for rest, sports and family",
     "a student who makes a weekly timetable rarely has to stay up all night before exams",
     "managing time well is managing life well"),
    ("the benefits of volunteering in the community",
     "volunteering brings benefits to both the community and the volunteer",
     "it helps people in need, such as elderly people, poor children and the environment",
     "volunteers gain experience, friends and a sense of meaning",
     "students who teach poor children at weekends often become more patient and responsible",
     "young people should spend some free time serving their community"),
    ("whether exams are the best way to measure students' ability",
     "exams are useful but should not be the only way to measure ability",
     "exams test knowledge and encourage students to review what they have learned",
     "they cannot measure creativity, kindness, teamwork or practical skills",
     "a student who is weak at exams may be excellent at art, sports or repairing machines",
     "schools should combine exams with projects, presentations and daily assessment"),
    ("the importance of friendship in life",
     "friendship is one of the most precious things in life",
     "true friends share joy, comfort us in sadness and give honest advice",
     "friends also motivate us to study harder and become better people",
     "when a student is ill, a good friend brings notes and explains missed lessons",
     "we should treasure and protect our true friendships"),
    ("how to reduce plastic waste in daily life",
     "everyone can reduce plastic waste with simple daily actions",
     "using cloth bags, refillable bottles and lunch boxes replaces single-use plastic",
     "sorting waste and recycling plastic helps factories reuse materials instead of producing new ones",
     "if each student refused one plastic bag a day, a school would save thousands of bags a year",
     "small habits, repeated by millions, can clean our planet"),
    ("the role of parents in children's education",
     "parents play an irreplaceable role in their children's education",
     "they create a home environment that values reading, curiosity and discipline",
     "their encouragement and attention give children confidence to overcome difficulties",
     "children whose parents ask about school every day usually try harder in class",
     "education succeeds best when school and family work together"),
    ("whether students should study abroad",
     "studying abroad can be a life-changing opportunity for students",
     "it offers advanced education and a chance to master a foreign language",
     "living independently in a new culture makes students mature and open-minded",
     "many students return home with new ideas that help their country's development",
     "students who have the chance should consider studying abroad seriously"),
    ("the benefits of learning to swim",
     "learning to swim is an essential life skill",
     "it can save your own life and help you rescue others in water accidents",
     "swimming is also excellent exercise that strengthens the whole body without harming joints",
     "in a country with many rivers and a long coastline like Vietnam, swimming skills are vital",
     "every child should be taught to swim as early as possible"),
    ("how artificial intelligence may change future jobs",
     "artificial intelligence will change future jobs in profound ways",
     "robots and smart software will take over repetitive tasks in factories and offices",
     "new jobs will appear in programming, data analysis and caring professions that need human emotions",
     "a worker who learns to use AI tools will be more valuable than one who fears them",
     "young people should prepare by learning technology and creativity together"),
    ("the importance of honesty in daily life",
     "honesty is a foundation of trust in daily life",
     "honest people are trusted by friends, teachers and employers",
     "telling the truth, even when it is difficult, prevents bigger problems later",
     "a student who admits a mistake can correct it, while a liar must invent more lies",
     "we should practise honesty in every small action"),
    ("whether handwriting is still important in the computer age",
     "handwriting remains important despite computers and phones",
     "writing by hand helps students remember information better than typing",
     "a handwritten letter or card carries personal feelings that a message cannot replace",
     "in exams without computers, clear handwriting also helps students present ideas well",
     "schools should continue teaching neat and fast handwriting"),
    ("the effects of fast food on young people's health",
     "fast food can seriously harm young people's health if eaten too often",
     "it contains much fat, salt and sugar but few vitamins and fibre",
     "regular fast-food meals lead to obesity, diabetes and heart problems at a young age",
     "teenagers who eat burgers and drink soda every day often gain weight quickly",
     "young people should enjoy fast food only occasionally and choose fresh food daily"),
    ("why school trips are valuable for students",
     "school trips are a valuable part of education",
     "they allow students to see real places they have only read about in books",
     "trips teach independence, teamwork and respect for nature and history",
     "visiting a museum or a historical site makes lessons unforgettable",
     "schools should organise meaningful trips every year"),
    ("the benefits of keeping a diary",
     "keeping a diary is a simple but powerful habit",
     "writing about daily events improves language skills and memory",
     "a diary helps people understand their feelings and learn from mistakes",
     "reading old diary pages years later shows how much a person has grown",
     "every student should try writing a few lines each evening"),
    ("whether competition is good for students",
     "healthy competition is good for students",
     "it motivates them to work harder and discover their own abilities",
     "competition also teaches them to accept defeat gracefully and respect winners",
     "in a running race, students train seriously because they want to do their best",
     "competition should encourage effort, not create hatred or excessive pressure"),
    ("the importance of protecting wild animals",
     "protecting wild animals is essential for the balance of nature",
     "every species plays a role in food chains and ecosystems",
     "wild animals also attract tourists and inspire art, science and medicine",
     "when bees disappear, farmers lose pollinators and crops fail",
     "humans must stop hunting and destroying habitats before it is too late"),
    ("how to be a good leader at school",
     "a good school leader serves others rather than commanding them",
     "he or she listens to classmates, shares work fairly and keeps promises",
     "a leader also stays calm in difficulties and encourages the team instead of blaming",
     "a class monitor who helps weak students earns real respect from everyone",
     "leadership begins with responsibility and kindness"),
    ("the advantages of public transport",
     "public transport brings many advantages to cities",
     "buses and trains carry many passengers, reducing traffic jams and air pollution",
     "using public transport is cheaper than owning and maintaining a private vehicle",
     "if more people took buses, streets would be quieter and safer for children",
     "cities should invest in clean and convenient public transport"),
    ("whether children should be allowed to have pets",
     "children should be allowed to have pets if the family can care for them",
     "pets teach children responsibility, patience and love for animals",
     "playing with a dog or cat also reduces stress and encourages outdoor activity",
     "a child who feeds a pet every day learns that love means daily care",
     "pets can become wonderful members of the family"),
    ("the role of sports in school education",
     "sports play an important role in school education",
     "they keep students physically fit and prevent obesity",
     "team sports teach cooperation, discipline and respect for rules",
     "students who play sports regularly often have better concentration and mood",
     "schools should give sports as much attention as academic subjects"),
    ("how to overcome failure in learning",
     "failure in learning is normal and can be overcome",
     "students should first accept the result calmly and find the real reasons for it",
     "then they should make a new plan, ask teachers for help and practise step by step",
     "many successful people failed exams when young but did not give up",
     "failure is not the opposite of success but a part of the road to it"),
    ("the benefits of learning coding for students",
     "learning coding benefits students even if they do not become programmers",
     "it develops logical thinking and problem-solving skills",
     "coding also allows students to create games, websites and useful applications",
     "a student who can code can build a website for a school club or family shop",
     "coding is a language of the future that students should explore"),
    ("whether newspapers are still useful today",
     "newspapers remain useful in the age of social media",
     "professional journalists check facts carefully before publishing news",
     "reading newspapers improves vocabulary and understanding of society",
     "while social media spreads rumours quickly, newspapers provide reliable analysis",
     "students should read trustworthy newspapers to become informed citizens"),
    ("the importance of family meals",
     "family meals are more important than many people think",
     "eating together gives family members time to talk and share their day",
     "children who eat with parents learn manners and healthier eating habits",
     "a simple dinner without phones can strengthen love between generations",
     "families should protect at least one meal a day together"),
    ("how tourism can benefit a local community",
     "tourism can bring great benefits to a local community",
     "visitors create jobs in hotels, restaurants, transport and handicrafts",
     "tourism also encourages residents to preserve nature and traditional culture",
     "a village with a beautiful waterfall can earn income while protecting its forest",
     "tourism should be developed sustainably so benefits last for generations"),
    ("whether students should learn traditional crafts",
     "students should have chances to learn traditional crafts",
     "crafts such as pottery, weaving and calligraphy preserve cultural heritage",
     "working with hands develops patience, creativity and respect for labour",
     "a student who makes a clay pot understands the skill behind handmade products",
     "traditional crafts connect young people with their roots"),
    ("the effects of noise pollution in cities",
     "noise pollution is a serious problem in modern cities",
     "constant traffic and construction noise damages hearing and sleep",
     "noise also causes stress, headaches and poor concentration at school and work",
     "students living near busy roads often find it hard to study at home",
     "cities need quieter transport, green spaces and strict noise rules"),
    ("why goal setting is important for students",
     "setting goals helps students succeed in learning and life",
     "clear goals give direction, so students know what to do each day",
     "achieving small goals builds confidence and motivation for bigger ones",
     "a student who aims to learn ten new words a day will know thousands in a year",
     "every student should write down goals and review them regularly"),
    ("the benefits of studying in a group",
     "studying in a group can be very effective for students",
     "group members explain difficult points to each other in simple ways",
     "studying together also creates motivation because nobody wants to let the group down",
     "before an exam, friends can test each other with questions and correct mistakes",
     "students should combine group study with quiet individual review"),
    ("whether money can buy happiness",
     "money can buy comfort but cannot buy true happiness",
     "money provides food, housing, education and security, which reduce worry",
     "however, love, health, friendship and meaning cannot be purchased",
     "a rich person without friends may feel lonelier than a poor person surrounded by family",
     "we should earn money honestly but value relationships more"),
    ("how to protect yourself online",
     "students must learn to protect themselves online",
     "using strong passwords and not sharing personal information prevents hacking and scams",
     "thinking carefully before clicking links or posting photos avoids many dangers",
     "a student who shares his address publicly may be contacted by strangers",
     "online safety is as important as safety in real life"),
    ("the importance of sleep for teenagers",
     "sleep is essential for teenagers' health and learning",
     "during sleep, the brain organises memories and the body grows and repairs itself",
     "lack of sleep causes poor concentration, bad mood and weaker immunity",
     "students who sleep eight hours usually perform better than those who study all night",
     "teenagers should protect their sleep as seriously as their study time"),
    ("whether artificial intelligence should be used in classrooms",
     "artificial intelligence can support classrooms if teachers guide its use",
     "AI tools can give instant feedback on writing and create personalised exercises",
     "students must not, however, let AI do all their thinking and homework",
     "using AI to check grammar is helpful, but copying an AI essay teaches nothing",
     "AI should be a learning assistant, never a replacement for effort"),
    ("the value of learning from mistakes",
     "mistakes are valuable teachers in life",
     "they show us exactly what we do not understand yet",
     "correcting mistakes makes knowledge deeper and more memorable",
     "a student who reviews wrong answers after a test rarely repeats the same errors",
     "we should not fear mistakes but learn from them bravely"),
    ("how planting trees helps the environment",
     "planting trees is one of the simplest ways to help the environment",
     "trees absorb carbon dioxide, produce oxygen and clean the air",
     "they also provide shade, prevent soil erosion and give homes to animals",
     "a single large tree can cool a street and shelter hundreds of birds",
     "every school and family should plant and care for trees"),
    ("whether students should choose careers based on passion or income",
     "students should consider both passion and income when choosing careers",
     "passion gives energy and satisfaction to work hard for many years",
     "income is also necessary for a stable life and supporting a family",
     "a person who loves teaching but earns too little may struggle, while a rich but unhappy worker suffers differently",
     "the wisest choice balances what you love with what society needs"),
]

WRITING_TEMPLATES = [
    ("In my opinion, {thesis}. First of all, {r1}. "
     "In addition, {r2}. For example, {example}. "
     "This shows that the topic deserves serious attention from students and society. "
     "It is especially important for young people, who are forming habits and values "
     "that will influence their whole future. When individuals take such issues seriously, "
     "families, schools and communities all benefit in the long run. "
     "For students, understanding this clearly can lead to better decisions at school, "
     "at home and in society as a whole. "
     "In conclusion, {conclusion}."),
    ("It is often argued that {thesis}. One important reason is that {r1}. "
     "Another reason is that {r2}. To illustrate this point, {example}. "
     "Clearly, the benefits and lessons are too important to ignore. "
     "In a rapidly changing world, young people need both knowledge and good judgement "
     "to make wise choices. Small decisions made every day gradually shape character, "
     "health and future opportunities. "
     "For students, recognising this early can lead to wiser decisions at school, "
     "at home and in society as a whole. Therefore, {conclusion}."),
    ("Personally, I believe that {thesis}. To begin with, {r1}. "
     "Moreover, {r2}. A clear example is that {example}. "
     "Such evidence proves that this issue affects our daily lives directly. "
     "It also reminds us that progress rarely comes from one big action, but from "
     "consistent effort over time. With awareness and determination, everyone can "
     "contribute to positive change. "
     "For students, seeing the issue from this angle can lead to better decisions "
     "at school, at home and in society as a whole. In short, {conclusion}."),
]

WRITING_RUBRIC = [
    "Nội dung (1,0 điểm): đúng chủ đề, có luận điểm rõ ràng, ít nhất hai lý do và một ví dụ cụ thể.",
    "Tổ chức (0,5 điểm): đoạn văn có câu chủ đề, các ý nối mạch lạc bằng từ nối (first, in addition, for example, in conclusion) và câu kết luận.",
    "Ngôn ngữ (0,7 điểm): từ vựng đa dạng, cấu trúc câu phong phú (mệnh đề quan hệ, điều kiện, so sánh), ít lỗi ngữ pháp ảnh hưởng nghĩa.",
    "Độ dài và trình bày (0,3 điểm): khoảng 120-150 từ, viết thành một đoạn văn hoàn chỉnh, chính tả và dấu câu đúng.",
]


def writing_pool():
    G = []
    for i, (topic, thesis, r1, r2, example, conclusion) in enumerate(WRITING_TOPICS):
        model = WRITING_TEMPLATES[i % len(WRITING_TEMPLATES)].format(
            thesis=thesis, r1=r1, r2=r2, example=example, conclusion=conclusion)
        G.append({
            "prompt": (f"Write a paragraph of about 120-150 words about {topic}. "
                       "Give clear reasons and at least one specific example to support your ideas."),
            "answer": model,
            "explanation": ("Bài mẫu nêu luận điểm ngay ở câu đầu, phát triển hai lý do bằng từ nối rõ ràng, "
                            "đưa ví dụ cụ thể rồi kết luận. Khi viết, hãy lập dàn ý ngắn (luận điểm - lý do 1 - lý do 2 - ví dụ - kết luận), "
                            "dùng từ nối và kiểm tra lại thì, hòa hợp chủ ngữ - động từ và dấu câu trước khi nộp."),
            "title": "Viết đoạn văn",
            "rubric": WRITING_RUBRIC,
        })
    return G


# ================================================================ LẮP RÁP ĐỀ

STRUCTURE = ("8 câu ngữ pháp nâng cao trắc nghiệm; 4 câu word form điền đáp án; "
             "4 câu collocation/phrasal verb trắc nghiệm; 4 câu đọc hiểu trắc nghiệm "
             "theo một đoạn văn gốc; 3 câu viết lại câu; 1 câu viết đoạn văn 120-150 từ")


def enrich_explanation(item):
    """Giải thích ngắn được bổ sung cách làm và mẹo loại trừ để đủ chi tiết."""
    ex = item["explanation"].strip()
    if len(ex.split()) >= 15:
        return ex
    return (ex + " Cách làm: gạch chân dấu hiệu trong câu (động từ, từ nối hoặc "
            "cấu trúc đi kèm), nhớ công thức/cụm cố định ở trên, loại trừ các "
            "lựa chọn sai cấu trúc hoặc sai nghĩa, rồi đọc lại cả câu với đáp án "
            "đã chọn để kiểm tra ngữ pháp và ngữ cảnh trước khi chốt.")


def make_mcq_question(qid, item, points, rng, prompt_override=None):
    options = [item["correct"]] + item["distractors"]
    rng.shuffle(options)
    answer = "ABCD"[options.index(item["correct"])]
    return {
        "id": qid,
        "type": "trac-nghiem",
        "title": item["title"],
        "prompt": prompt_override or item["prompt"],
        "options": options,
        "answer": answer,
        "explanation": enrich_explanation(item),
        "points": points,
        "rubric": [],
    }


def make_open_question(qid, item, qtype, points, rubric=None):
    return {
        "id": qid,
        "type": qtype,
        "title": item["title"],
        "prompt": item["prompt"],
        "options": [],
        "answer": item["answer"],
        "explanation": enrich_explanation(item),
        "points": points,
        "rubric": rubric if rubric is not None else item.get("rubric", []),
    }


REWRITE_RUBRIC = [
    "Đúng cấu trúc yêu cầu của câu viết lại (0,25 điểm).",
    "Giữ nguyên nghĩa câu gốc, đúng thì và chính tả (0,25 điểm).",
]


def build_exams():
    rng = random.Random(SEED)

    grammar, grammar_pool_size = allocate(
        grammar_pool() + grammar_pool_b() + grammar_pool_c(), 60 * 8, rng)
    collocation, collocation_pool_size = allocate(collocation_pool(), 60 * 4, rng)
    word_form, word_form_pool_size = allocate(word_form_pool(), 60 * 4, rng)
    rewrite, rewrite_pool_size = allocate(rewrite_pool(), 60 * 3, rng)

    grammar = fix_within_exam_duplicates(grammar, 8)
    collocation = fix_within_exam_duplicates(collocation, 4)
    word_form = fix_within_exam_duplicates(word_form, 4)
    rewrite = fix_within_exam_duplicates(rewrite, 3)

    reading = reading_pool()
    writing = writing_pool()
    rng.shuffle(reading)
    rng.shuffle(writing)
    assert len(reading) == 60, f"Đọc hiểu cần đúng 60 bộ, hiện có {len(reading)}"
    assert len(writing) == 60, f"Viết đoạn cần đúng 60 đề, hiện có {len(writing)}"

    exams = []
    for e in range(60):
        exam_id = f"anh-chuyen-{e + 1:02d}"
        topic, passage, reading_qs = reading[e]
        questions = []
        qno = 0

        def next_id():
            nonlocal qno
            qno += 1
            return f"{exam_id}-q{qno:02d}"

        # 8 ngữ pháp nâng cao x 0,25
        for item in grammar[e * 8:(e + 1) * 8]:
            questions.append(make_mcq_question(next_id(), item, 0.25, rng))
        # 4 word form x 0,50
        for item in word_form[e * 4:(e + 1) * 4]:
            questions.append(make_open_question(next_id(), item, "dien-dap-an", 0.5))
        # 4 collocation / phrasal verb x 0,25
        for item in collocation[e * 4:(e + 1) * 4]:
            questions.append(make_mcq_question(next_id(), item, 0.25, rng))
        # 4 đọc hiểu x 0,25 (đoạn văn nằm ở câu đọc hiểu đầu tiên)
        first_reading_no = qno + 1
        for idx, item in enumerate(reading_qs):
            if idx == 0:
                prompt = ("Read the following passage and answer the question.\n\n"
                          f"{passage}\n\n{item['prompt']}")
            else:
                prompt = (f"Based on the passage in Question {first_reading_no}, "
                          f"answer the following question.\n\n{item['prompt']}")
            questions.append(make_mcq_question(next_id(), item, 0.25, rng,
                                               prompt_override=prompt))
        # 3 viết lại câu x 0,50
        for item in rewrite[e * 3:(e + 1) * 3]:
            questions.append(make_open_question(
                next_id(), item, "viet-lai-cau", 0.5, rubric=REWRITE_RUBRIC))
        # 1 viết đoạn văn x 2,50
        questions.append(make_open_question(
            next_id(), writing[e], "viet-doan", 2.5))

        exams.append({
            "id": exam_id,
            "subject": "anh",
            "title": f"Đề thi chuyên Tiếng Anh số {e + 1:02d}",
            "topic": topic,
            "difficulty": ["Khó", "Rất khó", "Chuyên sâu"][e % 3],
            "time_minutes": 90,
            "total_score": 10,
            "structure": STRUCTURE,
            "questions": questions,
        })

    pool_sizes = {
        "ngữ pháp nâng cao": grammar_pool_size,
        "collocation/phrasal verb": collocation_pool_size,
        "word form": word_form_pool_size,
        "viết lại câu": rewrite_pool_size,
        "đọc hiểu (bộ đoạn văn)": len(reading),
        "viết đoạn văn": len(writing),
    }
    allocated = {
        "ngữ pháp nâng cao": grammar,
        "collocation/phrasal verb": collocation,
        "word form": word_form,
        "viết lại câu": rewrite,
    }
    return exams, pool_sizes, allocated


def validate(exams):
    assert len(exams) == 60, f"Cần đúng 60 đề, có {len(exams)}"
    exam_ids = set()
    type_counter = Counter()
    title_counter = Counter()
    answer_counter = Counter()
    all_prompts = Counter()
    for exam in exams:
        assert exam["id"] not in exam_ids, f"Trùng id đề {exam['id']}"
        exam_ids.add(exam["id"])
        assert exam["subject"] == "anh"
        assert exam["time_minutes"] == 90
        assert exam["total_score"] == 10
        assert exam["difficulty"] and exam["topic"] and exam["structure"]
        qs = exam["questions"]
        assert len(qs) == 24, f"{exam['id']} có {len(qs)} câu, cần 24"
        total = round(sum(q["points"] for q in qs), 6)
        assert total == 10.0, f"{exam['id']} tổng điểm {total} != 10"
        prompts = [q["prompt"].strip().lower() for q in qs]
        assert len(set(prompts)) == len(prompts), f"Trùng prompt trong {exam['id']}"
        qids = [q["id"] for q in qs]
        assert len(set(qids)) == len(qids), f"Trùng id câu trong {exam['id']}"
        for q in qs:
            type_counter[q["type"]] += 1
            title_counter[q["title"]] += 1
            all_prompts[q["prompt"].strip().lower()] += 1
            assert q["prompt"].strip() and q["answer"].strip(), q["id"]
            assert q["explanation"].strip(), q["id"]
            assert isinstance(q["rubric"], list), q["id"]
            assert q["points"] > 0, q["id"]
            if q["type"] == "trac-nghiem":
                assert len(q["options"]) == 4, q["id"]
                assert len({o.strip().lower() for o in q["options"]}) == 4, q["id"]
                assert q["answer"] in "ABCD" and len(q["answer"]) == 1, q["id"]
                assert q["options"]["ABCD".index(q["answer"])].strip(), q["id"]
                answer_counter[q["answer"]] += 1
            else:
                assert q["type"] in ("dien-dap-an", "viet-lai-cau", "viet-doan"), q["id"]
                assert q["options"] == [], q["id"]
            if q["type"] == "viet-doan":
                assert q["rubric"], f"{q['id']} thiếu rubric"
                words = len(q["answer"].split())
                assert 90 <= words <= 190, f"{q['id']} bài mẫu {words} từ"
    expected_types = {"trac-nghiem": 60 * 16, "dien-dap-an": 60 * 4,
                      "viet-lai-cau": 60 * 3, "viet-doan": 60}
    assert dict(type_counter) == expected_types, dict(type_counter)
    return type_counter, title_counter, answer_counter, all_prompts


def main():
    exams, pool_sizes, allocated = build_exams()
    type_counter, title_counter, answer_counter, all_prompts = validate(exams)

    OUT.parent.mkdir(parents=True, exist_ok=True)
    with OUT.open("w", encoding="utf-8") as f:
        json.dump(exams, f, ensure_ascii=False, indent=1)
        f.write("\n")

    total_q = sum(len(e["questions"]) for e in exams)
    print(f"Đã ghi {OUT}")
    print(f"Số đề: {len(exams)} | Tổng số câu: {total_q} | Câu/đề: 24 | "
          f"Thời gian: 90 phút | Thang điểm: 10")
    print("Câu theo dạng (type):")
    for t in ("trac-nghiem", "dien-dap-an", "viet-lai-cau", "viet-doan"):
        print(f"  {t}: {type_counter[t]} ({type_counter[t] // 60}/đề)")
    print("Câu theo phần (title):")
    for title, count in sorted(title_counter.items()):
        print(f"  {title}: {count} ({count // 60}/đề)")
    print("Kích thước ngân hàng (prompt khác nhau) và mức lặp tối đa giữa các đề:")
    for name, size in pool_sizes.items():
        if name in allocated:
            usage = Counter(it["prompt"].strip().lower() for it in allocated[name])
            print(f"  {name}: ngân hàng {size}, dùng {len(allocated[name])}, "
                  f"prompt khác nhau đã dùng {len(usage)}, lặp tối đa {max(usage.values())} lần")
        else:
            print(f"  {name}: ngân hàng {size}, dùng {size}, lặp tối đa 1 lần")
    repeated = sum(1 for c in all_prompts.values() if c > 1)
    print(f"Prompt khác nhau trên toàn bộ 60 đề: {len(all_prompts)}/{total_q} "
          f"(số prompt xuất hiện hơn 1 lần: {repeated}, "
          f"lặp tối đa {max(all_prompts.values())} lần)")
    print("Phân bố đáp án MCQ:", dict(sorted(answer_counter.items())))
    print("Kiểm tra: không trùng prompt trong cùng đề; đáp án MCQ đều thuộc A-D "
          "và khớp options; tổng điểm mỗi đề = 10. OK")


if __name__ == "__main__":
    main()
